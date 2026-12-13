package metrics

import (
	"context"
	"errors"
	"runtime"
	"time"

	"github.com/jackc/pgx/v5"
)

const maxCallerDepth = 32

type queryStartKey struct{}

type queryStart struct {
	method  RepositoryMethod
	started time.Time
}

type QueryTracer struct {
	recorder Recorder
}

func NewQueryTracer(recorder Recorder) QueryTracer {
	return QueryTracer{recorder: recorder}
}

func (t QueryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	return t.start(ctx)
}

func (t QueryTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	t.finish(ctx, data.Err)
}

func (t QueryTracer) TraceBatchStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceBatchStartData) context.Context {
	return t.start(ctx)
}

func (QueryTracer) TraceBatchQuery(context.Context, *pgx.Conn, pgx.TraceBatchQueryData) {}

func (t QueryTracer) TraceBatchEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceBatchEndData) {
	t.finish(ctx, data.Err)
}

func (QueryTracer) start(ctx context.Context) context.Context {
	return context.WithValue(ctx, queryStartKey{}, queryStart{method: callingRepositoryMethod(), started: time.Now()})
}

func (t QueryTracer) finish(ctx context.Context, err error) {
	start, ok := ctx.Value(queryStartKey{}).(queryStart)
	if !ok {
		return
	}

	outcome := CallSuccess

	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		outcome = CallError
	}

	t.recorder.QueryExecuted(start.method, outcome, time.Since(start.started))
}

func callingRepositoryMethod() RepositoryMethod {
	pcs := make([]uintptr, maxCallerDepth)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(3, pcs)])

	for {
		frame, more := frames.Next()

		if method, ok := repositoryMethodOf(frame.Function); ok {
			return method
		}

		if !more {
			return RepositoryMethodOther
		}
	}
}
