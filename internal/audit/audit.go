// Package audit пишет события аудита в той же транзакции, что и изменение.
package audit

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"reflect"

	"support_bot/internal/db/sqlcgen"
	"support_bot/internal/pkg/httplib"
	"support_bot/internal/store"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type Method string

const (
	MethodSession Method = "session"
	MethodToken   Method = "token"
	MethodBot     Method = "bot"
	MethodCtl     Method = "ctl"
	MethodSystem  Method = "system"
)

type Result string

const (
	ResultSuccess  Result = "success"
	ResultDenied   Result = "denied"
	ResultConflict Result = "conflict"
	ResultFailed   Result = "failed"
)

// Actor — инициатор действия. ID == uuid.Nil: нет учётки; невалидный IP: нет адреса.
type Actor struct {
	ID     uuid.UUID
	Login  string
	IP     netip.Addr
	Method Method
	OpID   string // идентификатор операции ctl; заменяет request id HTTP
}

type Event struct {
	Action, ObjectType, ObjectKey string
	Result                        Result
	Details                       map[string]any
}

type actorKey struct{}

func WithActor(ctx context.Context, a Actor) context.Context {
	return context.WithValue(ctx, actorKey{}, a)
}

func ActorFrom(ctx context.Context) (Actor, bool) {
	a, ok := ctx.Value(actorKey{}).(Actor)

	return a, ok
}

// Write вызывается внутри той же транзакции (store.ExecTx), что и изменение.
func Write(ctx context.Context, q *sqlcgen.Queries, e Event) error {
	a, ok := ActorFrom(ctx)
	if !ok {
		return errors.New("audit: no actor in context")
	}

	details := []byte("{}")
	if len(e.Details) > 0 {
		var err error

		if details, err = json.Marshal(e.Details); err != nil {
			return fmt.Errorf("marshal audit details: %w", err)
		}
	}

	reqID := a.OpID
	if reqID == "" {
		reqID = httplib.RequestIDFrom(ctx)
	}

	var ip *netip.Addr

	if a.IP.IsValid() {
		ip = &a.IP
	}

	if err := q.InsertAuditEvent(ctx, sqlcgen.InsertAuditEventParams{
		ActorID:    pgtype.UUID{Bytes: a.ID, Valid: a.ID != uuid.Nil},
		ActorLogin: a.Login,
		ActorIp:    ip,
		Method:     string(a.Method),
		Action:     e.Action,
		ObjectType: e.ObjectType,
		ObjectKey:  e.ObjectKey,
		Result:     string(e.Result),
		Details:    details,
		RequestID:  reqID,
	}); err != nil {
		return fmt.Errorf("insert audit event: %w", err)
	}

	return nil
}

// WriteStandalone пишет событие отказа/конфликта отдельной транзакцией после отката основной
// и всегда возвращает cause: исходное действие уже отклонено, поэтому сбой аудита только логируется.
func WriteStandalone(
	ctx context.Context,
	pool interface {
		Begin(context.Context) (pgx.Tx, error)
	},
	log *slog.Logger,
	e Event,
	cause error,
) error {
	if err := store.ExecTx(ctx, pool, func(q *sqlcgen.Queries) error {
		return Write(ctx, q, e)
	}); err != nil {
		log.ErrorContext(ctx, "write audit event",
			slog.String("action", e.Action),
			slog.String("result", string(e.Result)),
			slog.Any("error", err))
	}

	return cause
}

// Diff берёт только поля из allowed (json-имена): это разрешённый перечень, а не маскирование.
func Diff(old, updated any, allowed ...string) (map[string]any, error) {
	oldM, err := toMap(old)
	if err != nil {
		return nil, err
	}

	newM, err := toMap(updated)
	if err != nil {
		return nil, err
	}

	res := map[string]any{}

	for _, k := range allowed {
		ov, oldOK := oldM[k]
		nv, newOK := newM[k]

		if (!oldOK && !newOK) || (oldOK && newOK && reflect.DeepEqual(ov, nv)) {
			continue
		}

		ch := map[string]any{"new": nv}
		if old != nil {
			ch["old"] = ov
		}

		res[k] = ch
	}

	return res, nil
}

func toMap(v any) (map[string]any, error) {
	if v == nil {
		return map[string]any{}, nil
	}

	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("marshal diff value: %w", err)
	}

	var m map[string]any

	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("unmarshal diff value: %w", err)
	}

	return m, nil
}
