package semaphore

import (
	"context"
	"errors"
)

type Semaphore interface {
	Acquire()
	AcquireCtx(context.Context) error
	// Release() can panic(ErrUnnecessaryRelease) if you call it more times than Acquire(),
	// another way is to use TryerSemaphore
	Release()

	// Non-block uses
	TryerSemaphore

	// For functional use
	FunctionalSemaphore

	// Make gorutine with semaphore
	GoSemaphore

	Metrics
}

var (
	ErrPanicUnnecessaryRelease = errors.New("semaphore: unnecessary release")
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
		panic(ErrPanicUnnecessaryRelease)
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

// TryerSemaphore provides non-blocking semaphore operations.
type TryerSemaphore interface {
	TryAcquire() (ok bool)
	TryRelease() (ok bool)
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

// FunctionalSemaphore allows executing functions under semaphore control.
type FunctionalSemaphore interface {
	Do(do func())
	DoNonBlock(do func()) (started bool)
}

func (s *semaphore) Do(do func()) {
	s.tickets <- struct{}{}
	defer func() {
		<-s.tickets
	}()

	do()
}

func (s *semaphore) DoNonBlock(do func()) bool {
	select {
	case s.tickets <- struct{}{}:
	default:
		return false
	}

	defer func() {
		<-s.tickets
	}()

	do()

	return true
}

func DoWithSem(s FunctionalSemaphore, doFunc func()) {
	s.Do(doFunc)
}

func DoWithSemNonBlock(s FunctionalSemaphore, doFunc func()) {
	s.DoNonBlock(doFunc)
}

// GoSemaphore provides a way to run functions in goroutines under semaphore control.
type GoSemaphore interface {
	Go(do func())
	GoNonBlock(do func()) (started bool)
}

func (s *semaphore) Go(do func()) {
	s.tickets <- struct{}{}

	go func() {
		defer func() {
			<-s.tickets
		}()

		do()
	}()
}

func (s *semaphore) GoNonBlock(do func()) bool {
	select {
	case s.tickets <- struct{}{}:
	default:
		return false
	}

	go func() {
		defer func() {
			<-s.tickets
		}()

		do()
	}()

	return true
}

func GoWithSem(s GoSemaphore, doFunc func()) {
	s.Go(doFunc)
}

func GOWithSemNonBlock(s GoSemaphore, doFunc func()) {
	s.GoNonBlock(doFunc)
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
