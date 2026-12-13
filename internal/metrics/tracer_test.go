package metrics

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

type executedQuery struct {
	method  RepositoryMethod
	outcome CallOutcome
}

type queryRecorder struct {
	Noop
	executed []executedQuery
}

func (r *queryRecorder) QueryExecuted(method RepositoryMethod, outcome CallOutcome, _ time.Duration) {
	r.executed = append(r.executed, executedQuery{method: method, outcome: outcome})
}

func TestQueryTracerRecordsOutcome(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want CallOutcome
	}{
		{name: "success", err: nil, want: CallSuccess},
		{name: "no rows is success", err: pgx.ErrNoRows, want: CallSuccess},
		{name: "error", err: errors.New("boom"), want: CallError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recorder := &queryRecorder{}
			tracer := NewQueryTracer(recorder)

			ctx := tracer.TraceQueryStart(t.Context(), nil, pgx.TraceQueryStartData{})
			tracer.TraceQueryEnd(ctx, nil, pgx.TraceQueryEndData{Err: tc.err})

			want := executedQuery{method: RepositoryMethodOther, outcome: tc.want}

			if len(recorder.executed) != 1 || recorder.executed[0] != want {
				t.Fatalf("executed = %+v, want [%+v]", recorder.executed, want)
			}
		})
	}
}

func TestQueryTracerRecordsBatches(t *testing.T) {
	recorder := &queryRecorder{}
	tracer := NewQueryTracer(recorder)

	ctx := tracer.TraceBatchStart(t.Context(), nil, pgx.TraceBatchStartData{})
	tracer.TraceBatchQuery(ctx, nil, pgx.TraceBatchQueryData{})
	tracer.TraceBatchQuery(ctx, nil, pgx.TraceBatchQueryData{})
	tracer.TraceBatchEnd(ctx, nil, pgx.TraceBatchEndData{})

	if len(recorder.executed) != 1 {
		t.Fatalf("executed = %+v, want one record per batch", recorder.executed)
	}
}

func TestQueryTracerIgnoresEndWithoutStart(t *testing.T) {
	recorder := &queryRecorder{}

	NewQueryTracer(recorder).TraceQueryEnd(t.Context(), nil, pgx.TraceQueryEndData{})

	if len(recorder.executed) != 0 {
		t.Fatalf("executed = %+v, want none", recorder.executed)
	}
}
