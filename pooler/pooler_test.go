package pooler

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

type mockGen struct {
	calls       atomic.Int32
	failOnFirst bool
}

func (m *mockGen) Gen(ctx context.Context) ([]int, error) {
	m.calls.Add(1)
	if m.failOnFirst && m.calls.Load() == 1 {
		return nil, errors.New("gen error")
	}

	return []int{1, 2, 3, 4, 5}, nil
}

func (m *mockGen) MaxRetries() int {
	return 5
}

func (m *mockGen) ErrCallback(err error) {
	// просто заглушка
}

// --- ТЕСТ 1: базовый сценарий
func TestPoolBasic(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	gen := &mockGen{}
	p := New(ctx, 3, gen)

	got := make([]int, 0)
	for i := 0; i < 3; i++ {
		v, err := p.Pop(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		got = append(got, v)
	}

	if len(got) != 3 {
		t.Errorf("expected 3 elements, got %d", len(got))
	}
}

// --- ТЕСТ 2: отмена контекста
func TestPoolCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	gen := &mockGen{}
	p := New(ctx, 2, gen)

	cancel() // сразу отменяем контекст

	_, err := p.Pop(ctx)
	if err == nil {
		t.Errorf("expected error due to canceled context")
	}
}

// --- ТЕСТ 3: ошибка генератора (первая попытка)
func TestPoolGeneratorError(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	gen := &mockGen{failOnFirst: true}
	p := New(ctx, 2, gen)

	v, err := p.Pop(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != 1 && v != 2 {
		t.Errorf("unexpected value: %v", v)
	}
}

func TestPoolClosedPoper(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	gen := &mockGen{}
	p := New(ctx, 1, gen).(*pool[int])

	// Прерываем контекст, чтобы manager закрыл poper
	cancel()

	time.Sleep(10 * time.Millisecond) // дать менеджеру шанс закрыть канал

	_, err := p.Pop(context.Background())
	if err == nil || err.Error() != "gen dropped, no data" {
		t.Errorf("expected gen dropped error, got: %v", err)
	}
}

func TestPoolClosedReserve(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	// Генератор, который сразу фейлится
	gen := &mockGenAlwaysFail{}
	p := New(ctx, 1, gen).(*pool[int])

	// Ждем немного, чтобы generator закрыл reserve
	time.Sleep(50 * time.Millisecond)

	_, err := p.pop(ctx)
	if err == nil || err.Error() != "generator dropped" {
		t.Errorf("expected generator dropped error, got: %v", err)
	}
}

// Генератор, который всегда фейлится
type mockGenAlwaysFail struct{}

func (m *mockGenAlwaysFail) Gen(ctx context.Context) ([]int, error) {
	return nil, errors.New("fatal gen error")
}

func (m *mockGenAlwaysFail) MaxRetries() int {
	return 2
}

func (m *mockGenAlwaysFail) ErrCallback(err error) {
	// заглушка
}

func TestPoolGeneratorFatalError(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	// Генератор всегда возвращает ошибку
	gen := &mockGenAlwaysFail{}
	p := New(ctx, 1, gen)

	_, err := p.Pop(ctx)
	if err == nil {
		t.Errorf("expected error from generator after retries")
	}
}

func TestPoolMultipleRefills(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	gen := &mockGen{}
	p := New(ctx, 2, gen)

	var values []int
	for i := 0; i < 6; i++ { // больше capacity
		v, err := p.Pop(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		values = append(values, v)
	}

	if len(values) != 6 {
		t.Errorf("expected 6 values, got %d", len(values))
	}
}
