package agent

import (
	"context"

	"github.com/0funct0ry/clawhammer/internal/runner/executor/docker"
	"github.com/0funct0ry/clawhammer/internal/runner/proto"
)

// router sends shell Jobs to the shell executor and everything else to the container executor.
// It exists only on a container Runner that also has allow_shell = true.
type router struct{ container, shell Executor }

func (r router) Run(ctx context.Context, p *proto.JobPayload, sink docker.Sink) proto.Result {
	if p.Executor == "shell" {
		return r.shell.Run(ctx, p, sink)
	}
	return r.container.Run(ctx, p, sink)
}

func (r router) Sweep(ctx context.Context, active func(string) bool) (int, error) {
	a, err := r.container.Sweep(ctx, active)
	b, err2 := r.shell.Sweep(ctx, active)
	if err == nil {
		err = err2
	}
	return a + b, err
}
