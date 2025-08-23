package semaphore

import (
	"context"
	"errors"
)

type Semaphore interface {
	Acquire()
	// this Release() can panic(ErrUnnecessaryRelease) if you call it more times than Acquire(),
	// another way is to use TryRelease()
	Release()

	AcquireCtx(context.Context) error

	// non-block uses
	TryAcquire() bool
	TryRelease() bool

	Metrics
}

var (
	ErrUnnecessaryRelease = errors.New("semaphore: unnecessary release")
)

type semaphore struct {
	tickets chan struct{}
}

func New(capacity uint) Semaphore {
	return &semaphore{
		tickets: make(chan struct{}, capacity),
	}
}

func (s *semaphore) Acquire() {
	s.tickets <- struct{}{}
}

func (s *semaphore) Release() {
	select {
	case <-s.tickets:
	default:
		panic(ErrUnnecessaryRelease)
	}
}

func (s *semaphore) AcquireCtx(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return context.Cause(ctx)
	case s.tickets <- struct{}{}:
		return nil
	}
}

func (s *semaphore) TryAcquire() bool {
	select {
	case s.tickets <- struct{}{}:
		return true
	default:
		return false
	}
}

func (s *semaphore) TryRelease() bool {
	select {
	case <-s.tickets:
		return true
	default:
		return false
	}
}

// Metrics info
// Values may become stale immediately under concurrent operations,
// so use only for metrics/observation, not for program logic.
type Metrics interface {
	Capacity() int
	Available() int
}

func (s *semaphore) Capacity() int {
	return cap(s.tickets)
}

func (s *semaphore) Available() int {
	return cap(s.tickets) - len(s.tickets)
}
