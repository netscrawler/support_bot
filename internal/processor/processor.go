// Package processor задаёт обработку данных перед генерацией отчёта.
package processor

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"support_bot/internal/models"
	"support_bot/internal/processor/pipeline"
)

type RunnerRegistry struct {
	reg map[string]pipeline.Runner
}

func NewReg() *RunnerRegistry {
	return &RunnerRegistry{
		reg: make(map[string]pipeline.Runner),
	}
}

func (r *RunnerRegistry) Register(name string, runner pipeline.Runner) {
	r.reg[strings.ToLower(name)] = runner
}

func (r *RunnerRegistry) Get(name string) (pipeline.Runner, error) {
	rn, ok := r.reg[strings.ToLower(name)]
	if !ok {
		return nil, fmt.Errorf("runner not found: %s", name)
	}

	return rn, nil
}

type Processor struct {
	reg *RunnerRegistry
	log *slog.Logger
}

func NewProcessor(reg *RunnerRegistry, log *slog.Logger) *Processor {
	return &Processor{
		reg: reg,
		log: log,
	}
}

func (p *Processor) Process(
	ctx context.Context,
	data models.Dataset,
	pipe *pipeline.Pipeline,
) (models.Dataset, error) {
	p.log.InfoContext(
		ctx,
		"start pipeline",
		slog.Any("pipeline_name", pipe.Name),
		slog.Any("steps_count", len(pipe.Steps)),
	)

	now := time.Now()

	defer func() {
		dur := time.Since(now)
		p.log.InfoContext(
			ctx,
			"finish pipeline",
			slog.Any("pipeline_name", pipe.Name),
			slog.Any("duration", dur),
		)
	}()

	for _, step := range pipe.Steps {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("stopped on step %s: %w", step.ID, err)
		}

		rn, err := p.reg.Get(step.Type)
		if err != nil {
			return nil, fmt.Errorf(
				"failed to get runner for step %s: %w",
				step.Type,
				err,
			)
		}

		stepStart := time.Now()

		p.log.DebugContext(
			ctx,
			"start process step",
			slog.Any("step_id", step.ID),
			slog.Any("step_type", step.Type),
		)

		out, err := rn.Run(ctx, step, data)
		if err != nil {
			return nil, fmt.Errorf(
				"failed pipeline on step %s: %w",
				step.ID,
				err,
			)
		}

		p.log.DebugContext(
			ctx,
			"stop process step",
			slog.Any("step_id", step.ID),
			slog.Any("step_type", step.Type),
			slog.Any("duration", time.Since(stepStart)),
		)

		data = out
	}

	return data, nil
}
