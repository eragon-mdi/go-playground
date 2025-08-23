package pooler

import (
	"context"
	"errors"
)

type Pool[T any] interface {
	Pop(context.Context) (T, error)
	Refresh() error
}

type pool[T any] struct {
	poper      chan T        // for Pop()
	refreshReq chan struct{} // for Refresh()

	pool    []T      // no critcial zone, only manager work with this pool
	reserve chan []T // generator append this chanel, manager taking

	g        Generator[T] // user can use custom gen
	capacity int
}

func New[T any](ctx context.Context, capacity int, gen Generator[T]) Pool[T] {
	p := pool[T]{
		capacity: capacity,
		pool:     make([]T, 0, capacity),
		poper:    make(chan T),
		g:        gen,

		reserve:    make(chan []T, 1),
		refreshReq: make(chan struct{}),
	}

	go p.manager(ctx)
	go p.generator(ctx)

	return &p
}

func (p *pool[T]) Pop(ctx context.Context) (T, error) {
	var nilT T

	select {
	case <-ctx.Done():
		return nilT, context.Cause(ctx)
	case v, ok := <-p.poper:
		if !ok {
			return nilT, errors.New("gen dropped, no data")
		}
		return v, nil
	}
}

func (p *pool[T]) Refresh() error {
	select {
	case p.refreshReq <- struct{}{}:
		return nil
	default:
		return errors.New("refresh already requested")
	}
}

// ///////////////////////////////////
func (p *pool[T]) manager(ctx context.Context) {
	for {
		v, err := p.pop(ctx)
		if err != nil {
			close(p.poper)
			return
		}

		select {
		case <-ctx.Done():
			return
		case p.poper <- v:
		case <-p.refreshReq:
			_ = p.forceSwap(ctx)
		}
	}
}

func (p *pool[T]) forceSwap(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return context.Cause(ctx)
	case reservePool, ok := <-p.reserve:
		if !ok {
			return errors.New("generator dropped")
		}
		n := min(len(reservePool), p.capacity)
		p.pool = append(p.pool[:0], reservePool[:n]...)
	}
	return nil
}

func (p *pool[T]) pop(ctx context.Context) (nilT T, err error) {
	if len(p.pool) < 1 {
		if err := p.forceSwap(ctx); err != nil {
			return nilT, err
		}
	}

	lastIdx := len(p.pool) - 1
	last := p.pool[lastIdx]
	p.pool = p.pool[:lastIdx]

	return last, nil
}

// //////////////////////////////////////
type Generator[T any] interface {
	Gen(context.Context) ([]T, error)
	MaxRetries() int
	ErrCallback(error)
}

func (p *pool[T]) generator(ctx context.Context) {
	for {
		newR, err := p.genReserve(ctx)
		if err != nil {
			close(p.reserve)
			p.g.ErrCallback(err)
			return
		}

		n := min(len(newR), p.capacity)

		select {
		case p.reserve <- newR[:n]:
		case <-ctx.Done():
			return
		}
	}
}

func (p *pool[T]) genReserve(ctx context.Context) (elems []T, err error) {
	for range max(p.g.MaxRetries(), 1) {
		elems, err = p.g.Gen(ctx)
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, err
	}

	return elems, nil
}
