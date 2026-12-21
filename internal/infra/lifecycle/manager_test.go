package lifecycle

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

type stubComponent struct {
	name    string
	stopFn  func(ctx context.Context) error
	stopped atomic.Bool
	stopSeq *[]string
	onStop  func()
}

func (s *stubComponent) Name() string { return s.name }

func (s *stubComponent) Start(context.Context) error { return nil }

func (s *stubComponent) Stop(ctx context.Context) error {
	if s.onStop != nil {
		s.onStop()
	}
	s.stopped.Store(true)
	if s.stopSeq != nil {
		*s.stopSeq = append(*s.stopSeq, s.name)
	}
	if s.stopFn != nil {
		return s.stopFn(ctx)
	}
	return nil
}

func TestManagerStopReverseOrder(t *testing.T) {
	var seq []string
	lifecycleManager := New()
	lifecycleManager.Register(&stubComponent{name: "postgres", stopSeq: &seq})
	lifecycleManager.Register(&stubComponent{name: "redis", stopSeq: &seq})
	lifecycleManager.Register(&stubComponent{name: "http", stopSeq: &seq})

	if err := lifecycleManager.Stop(context.Background()); err != nil {
		t.Fatalf("Stop() error = %v", err)
	}

	want := []string{"http", "redis", "postgres"}
	if len(seq) != len(want) {
		t.Fatalf("stop order = %v, want %v", seq, want)
	}
	for i := range want {
		if seq[i] != want[i] {
			t.Fatalf("stop order = %v, want %v", seq, want)
		}
	}
}

func TestManagerStopContinuesAfterError(t *testing.T) {
	httpComp := &stubComponent{
		name: "http",
		stopFn: func(context.Context) error {
			return errors.New("http stop failed")
		},
	}
	redisComp := &stubComponent{name: "redis"}
	pgComp := &stubComponent{name: "postgres"}

	lifecycleManager := New()
	lifecycleManager.Register(pgComp)
	lifecycleManager.Register(redisComp)
	lifecycleManager.Register(httpComp)

	err := lifecycleManager.Stop(context.Background())
	if err == nil {
		t.Fatal("Stop() error = nil, want combined error")
	}
	if !httpComp.stopped.Load() || !redisComp.stopped.Load() || !pgComp.stopped.Load() {
		t.Fatal("expected remaining components to still stop after an earlier error")
	}
}

func TestManagerStopHonorsTimeout(t *testing.T) {
	hang := &stubComponent{
		name: "http",
		stopFn: func(ctx context.Context) error {
			<-ctx.Done()
			return ctx.Err()
		},
	}
	redisComp := &stubComponent{name: "redis"}

	lifecycleManager := New()
	lifecycleManager.Register(redisComp)
	lifecycleManager.Register(hang)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	start := time.Now()
	err := lifecycleManager.Stop(ctx)
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("Stop() error = nil, want timeout error")
	}
	if elapsed > time.Second {
		t.Fatalf("Stop() took %s, want it to return after timeout", elapsed)
	}
	if !redisComp.stopped.Load() {
		t.Fatal("expected redis to still be closed after http timeout")
	}
}

func TestManagerStopEmpty(t *testing.T) {
	lifecycleManager := New()
	if err := lifecycleManager.Stop(context.Background()); err != nil {
		t.Fatalf("Stop() error = %v", err)
	}
}
