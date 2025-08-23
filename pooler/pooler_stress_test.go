//go:build stress
// +build stress

package pooler

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// стресс тесты
/////////////////////////////////////////////////////////

type slowGen struct {
	delay time.Duration
	data  []int
}

func (g *slowGen) Gen(ctx context.Context) ([]int, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(g.delay):
		return g.data, nil
	}
}

func (g *slowGen) MaxRetries() int {
	return 1
}

func (g *slowGen) ErrCallback(err error) {
	// заглушка
}

func TestPoolConcurrency(t *testing.T) {
	tests := []struct {
		name       string
		genDelay   time.Duration
		timeout    time.Duration
		expectFail bool
	}{
		{
			name:       "fast generator",
			genDelay:   0,
			timeout:    100 * time.Millisecond,
			expectFail: false,
		},
		{
			name:       "acceptable delay",
			genDelay:   20 * time.Millisecond,
			timeout:    200 * time.Millisecond,
			expectFail: false,
		},
		{
			name:       "too big delay",
			genDelay:   300 * time.Millisecond,
			timeout:    100 * time.Millisecond,
			expectFail: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			gen := &slowGen{
				delay: tt.genDelay,
				data:  []int{1, 2, 3, 4, 5},
			}
			pool := New(ctx, 3, gen)

			const goroutines = 10
			var wg sync.WaitGroup
			var failed atomic.Int32

			for i := 0; i < goroutines; i++ {
				wg.Add(1)
				go func(id int) {
					defer wg.Done()

					popCtx, cancelPop := context.WithTimeout(ctx, tt.timeout)
					defer cancelPop()

					_, err := pool.Pop(popCtx)
					if err != nil {
						failed.Add(1)
					}
				}(i)

				time.Sleep(10 * time.Millisecond) // имитируем постепенный старт горутин
			}

			wg.Wait()

			if tt.expectFail {
				if failed.Load() == 0 {
					t.Errorf("expected some failures, but all succeeded")
				}
			} else {
				if failed.Load() > 0 {
					t.Errorf("expected no failures, but got %d", failed.Load())
				}
			}
		})
	}
}

func TestPoolHighLoad(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	data := make([]int, 10000)
	gen := &slowGen{
		delay: 300 * time.Millisecond,
		data:  data,
	}
	pool := New(ctx, 1000, gen)

	const goroutines = 1000000
	var wg sync.WaitGroup

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			popCtx, cancelPop := context.WithTimeout(ctx, 10*time.Second)
			defer cancelPop()
			_, _ = pool.Pop(popCtx)
		}()
	}

	wg.Wait()
}
