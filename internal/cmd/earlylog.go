package cmd

import (
	"context"
	"log/slog"
	"sync"
)

// earlyLogger buffers structured log records emitted during the window
// before crushlog.Setup runs (config load and provider resolution log
// before the file logger exists). Once Setup installs the real handler,
// DrainInto replays the buffered records into it, so early diagnostics are
// kept instead of discarded.
//
// The buffer is bounded so a logging loop cannot grow without limit. Records
// are stored rather than pre-formatted text, so replay keeps the attribute
// structure of the log handler that ends up receiving them.
var earlyLogger = newEarlyLogger()

// earlyBufferCap is the maximum number of records buffered before Setup.
const earlyBufferCap = 512

func newEarlyLogger() *earlyLoggerImpl {
	return &earlyLoggerImpl{state: &earlyLoggerState{}}
}

// earlyLoggerState is shared by every handler derived through WithAttrs or
// WithGroup, so a single drain flushes all of them.
type earlyLoggerState struct {
	mu      sync.Mutex
	records []pendingRecord
	done    bool
	target  slog.Handler
}

type pendingRecord struct {
	record slog.Record
	attrs  []slog.Attr
	groups []string
}

type earlyLoggerImpl struct {
	state  *earlyLoggerState
	attrs  []slog.Attr
	groups []string
}

// Enabled reports true for every level: filtering is left to the handler
// that receives the replayed records.
func (e *earlyLoggerImpl) Enabled(context.Context, slog.Level) bool { return true }

// Handle buffers the record, or forwards it once setup has completed.
func (e *earlyLoggerImpl) Handle(ctx context.Context, r slog.Record) error {
	e.state.mu.Lock()
	if e.state.done {
		target := e.state.target
		e.state.mu.Unlock()
		return replay(target, pendingRecord{record: r, attrs: e.attrs, groups: e.groups})
	}

	// Drop the oldest record when at capacity so the newest diagnostics,
	// which are usually the ones that matter, survive.
	if len(e.state.records) >= earlyBufferCap {
		copy(e.state.records, e.state.records[1:])
		e.state.records = e.state.records[:len(e.state.records)-1]
	}
	e.state.records = append(e.state.records, pendingRecord{
		record: r.Clone(),
		attrs:  append([]slog.Attr(nil), e.attrs...),
		groups: append([]string(nil), e.groups...),
	})
	e.state.mu.Unlock()
	return nil
}

// WithAttrs returns a handler that carries the given attributes.
func (e *earlyLoggerImpl) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &earlyLoggerImpl{
		state:  e.state,
		attrs:  append(append([]slog.Attr(nil), e.attrs...), attrs...),
		groups: e.groups,
	}
}

// WithGroup returns a handler that carries the given group name.
func (e *earlyLoggerImpl) WithGroup(name string) slog.Handler {
	if name == "" {
		return e
	}
	return &earlyLoggerImpl{
		state:  e.state,
		attrs:  e.attrs,
		groups: append(append([]string(nil), e.groups...), name),
	}
}

// DrainInto stops buffering and replays every buffered record into target.
// Subsequent records are forwarded to target directly. Only the first call
// has an effect.
func (e *earlyLoggerImpl) DrainInto(target slog.Handler) {
	if target == nil {
		return
	}

	e.state.mu.Lock()
	if e.state.done {
		e.state.mu.Unlock()
		return
	}
	e.state.done = true
	e.state.target = target
	records := e.state.records
	e.state.records = nil
	e.state.mu.Unlock()

	for _, pr := range records {
		_ = replay(target, pr)
	}
}

// replay writes one buffered record into target, reapplying the handler
// context (groups and attributes) that was in effect when it was logged.
func replay(target slog.Handler, pr pendingRecord) error {
	h := target
	for _, g := range pr.groups {
		h = h.WithGroup(g)
	}
	if len(pr.attrs) > 0 {
		h = h.WithAttrs(pr.attrs)
	}
	return h.Handle(context.Background(), pr.record)
}
