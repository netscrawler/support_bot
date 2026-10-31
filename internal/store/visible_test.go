package store

import (
	"errors"
	"testing"

	"support_bot/internal/models"

	"github.com/jackc/pgx/v5"
)

// guarded — тестовый заменитель ресурсов с ограниченной видимостью:
// виден не всем, next — зависимый шаг вроде чтения ETag.
type guarded struct {
	name    string
	visible bool
}

func (g guarded) visibleTo() bool { return g.visible }

func TestGetVisible_InvisibleObjectAsNotFound(t *testing.T) {
	g := guarded{name: "secret", visible: false}

	obj, err := GetVisible(
		func() (guarded, error) { return g, nil },
		guarded.visibleTo,
		func(guarded) (guarded, error) {
			t.Error("dependent step ran before the visibility check")

			return guarded{}, nil
		},
	)
	if !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("GetVisible() error = %v, want models.ErrNotFound", err)
	}

	if obj != (guarded{}) {
		t.Fatalf("GetVisible() = %v, want zero value", obj)
	}
}

func TestGetVisible_VisibleObject(t *testing.T) {
	g := guarded{name: "shared", visible: true}

	obj, err := GetVisible(
		func() (guarded, error) { return g, nil },
		guarded.visibleTo,
		func(in guarded) (guarded, error) {
			in.name += ":etag"

			return in, nil
		},
	)
	if err != nil {
		t.Fatalf("GetVisible() error = %v, want nil", err)
	}

	if obj.name != "shared:etag" {
		t.Fatalf("GetVisible() = %v, want object passed through next", obj)
	}
}

func TestGetVisible_LoadNotFound(t *testing.T) {
	obj, err := GetVisible(
		func() (guarded, error) { return guarded{}, pgx.ErrNoRows },
		func(guarded) bool {
			t.Error("visibility checked for a missing object")

			return true
		},
		func(guarded) (guarded, error) {
			t.Error("dependent step ran for a missing object")

			return guarded{}, nil
		},
	)
	if !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("GetVisible() error = %v, want models.ErrNotFound", err)
	}

	if obj != (guarded{}) {
		t.Fatalf("GetVisible() = %v, want zero value", obj)
	}
}
