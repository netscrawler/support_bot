package pipeline

import (
	"context"
	"errors"
	"time"

	"support_bot/internal/metrics"
	"support_bot/internal/models"
	"support_bot/internal/processor/lua"
)

// LuaRunner выполняет этап пайплайна через Lua-скрипт.
type LuaRunner struct {
	// mng создаёт изолированные Lua-плагины для этапов.
	mng *lua.Manager
}

// NewLuaRunner создаёт исполнитель Lua-этапов с указанным менеджером плагинов.
func NewLuaRunner(mng *lua.Manager) *LuaRunner {
	return &LuaRunner{mng: mng}
}

// Run выполняет встроенный или сохранённый Lua-скрипт и учитывает время и ошибки.
func (l *LuaRunner) Run(
	ctx context.Context,
	step Step,
	data models.Dataset,
) (_ models.Dataset, err error) {
	var (
		plug   *lua.Plugin
		script string
	)

	start := time.Now()

	// Текст скрипта имеет приоритет над именем сохранённого скрипта.
	switch {
	case step.Script != "":
		script = "inline"
		plug, err = l.mng.NewPlugin(ctx, step.Script)

	case step.ScriptName != "":
		script = step.ScriptName
		plug, err = l.mng.NewPluginFromName(ctx, step.ScriptName)

	default:
		return nil, errors.New(
			"unknown lua plugin from step, step must contain script_name or script",
		)
	}

	defer func() {
		metrics.LuaDuration.WithLabelValues(script).
			Observe(time.Since(start).Seconds())

		if err != nil {
			metrics.LuaErrors.WithLabelValues(script, metrics.Reason(err)).Inc()
		}
	}()

	if err != nil {
		return nil, err
	}

	out, err := plug.Execute(ctx, data)
	if err != nil {
		return nil, err
	}

	return out, nil
}
