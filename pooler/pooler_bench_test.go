//go:build bench
// +build bench

package pooler

import (
	"context"
	"errors"
	"math/rand"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// бенчмарки
// ////////////////////////////////////////////////////////////////////////////

type genString struct {
	delay time.Duration
	data  []string
}

func (g *genString) Gen(ctx context.Context) ([]string, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(g.delay):
		return g.data, nil
	}
}

func (g *genString) MaxRetries() int {
	return 1
}

func (g *genString) ErrCallback(err error) {
	// заглушка
}

// сколько операций Pop() пул выдерживает при разных capacity
/*
| Capacity | ns/op (нс на операцию) | allocs/op (аллоц. на операцию) |
| -------- | ---------------------- | ------------------------------ |
| 50       | \~7.8 ms               | 0                              |
| 100      | \~3.9 ms               | 0                              |
| 500      | \~0.74 ms              | 0                              |
| 1000     | \~0.37 ms              | 0                              |
*/
func BenchmarkPoolPop(b *testing.B) {
	ctx := context.Background()

	data := randomMany()

	gen := &genString{
		delay: 300 * time.Millisecond,
		data:  data,
	}

	capacities := []int{50, 100, 500, 1000}
	names := []string{"50", "100", "500", "1000"}

	for i, cap := range capacities {
		cap := cap

		b.Run("capacity="+names[i], func(b *testing.B) {
			pool := New(ctx, cap, gen)

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				v, err := pool.Pop(ctx)
				if err != nil {
					b.Fatal(err)
				}
				_ = v
			}
		})
	}
}

/*
| concurrency (горутин) | b.N (число операций) | Время на операцию (мс) | Память на операцию (кБ) | Аллокаций на операцию |
| --------------------- | -------------------- | ---------------------- | ----------------------- | --------------------- |
| 10                    | 1200                 | 2.0                    | 4.6                     | 61                    |
| 50                    | 100                  | 10.0                   | 22.8                    | 302                   |
| 100                   | 100                  | 20.1                   | 45.3                    | 604                   |
| 200                   | 100                  | 40.2                   | 90.4                    | 1206                  |
*/
func BenchmarkPoolPopConcurrent(b *testing.B) {
	ctx := context.Background()

	data := randomMany()

	gen := &genString{
		delay: 100 * time.Millisecond,
		data:  data,
	}

	capacity := 500
	pool := New(ctx, capacity, gen)

	// Кол-во горутин, которые будут параллельно вызывать Pop()
	concurrencyLevels := []int{10, 50, 100, 200}

	for _, conc := range concurrencyLevels {
		conc := conc
		b.Run("concurrency="+strconv.Itoa(conc), func(b *testing.B) {
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				var wg sync.WaitGroup
				wg.Add(conc)

				for j := 0; j < conc; j++ {
					go func() {
						defer wg.Done()
						// Для каждого вызова Pop() используем отдельный контекст с таймаутом
						popCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
						defer cancel()

						v, err := pool.Pop(popCtx)
						if err != nil {
							b.Errorf("Pop error: %v", err)
							return
						}
						_ = v
					}()
				}

				wg.Wait()
			}
		})
	}
}

/*
Входные условия:
  - delay генератора = 300 ms
  - таймаут Pop = 1s
  - данные: слайс случайных строк (randomMany())

|  Capacity | Concurrency | ns/op (≈ время итерации) | Timeouts | % Timeout |       B/op | Allocs/op |
| --------: |  ---------: | -----------------------: | -------: | --------: | ---------: |  --------:|
|      1000 |        1000 |      300993886 (~0.30 s) |        0 |     0.00% |     488610 |      6378 |
|      1000 |       10000 |     1029044886 (~1.03 s) |     7000 |    70.00% |   10960448 |     88230 |
|      1000 |       50000 |     1111315394 (~1.11 s) |    47000 |    94.00% |   54708992 |    439522 |
|      1000 |      100000 |     1187041572 (~1.18 s) |    97000 |    97.00% |   92056192 |    849369 |
|     10000 |        1000 |       32885021 (~0.03 s) |        0 |     0.00% |     452437 |      6047 |
|     10000 |       10000 |      304047966 (~0.30 s) |        0 |     0.00% |    4950250 |     64900 |
|     10000 |       50000 |     1070586487 (~1.07 s) |    20000 |    40.00% |   31946400 |    399445 |
|     10000 |      100000 |     1158462015 (~1.15 s) |    70000 |    70.00% |   64315264 |    799637 |
|     50000 |        1000 |       32886985 (~0.03 s) |        0 |     0.00% |     452318 |      6045 |
|     50000 |       10000 |      303677980 (~0.30 s) |        0 |     0.00% |    4951906 |     64917 |
|     50000 |       50000 |     1072863726 (~1.07 s) |    20000 |    40.00% |   31955328 |    399538 |
|     50000 |      100000 |     1158208662 (~1.15 s) |    70000 |    70.00% |   64703232 |    799480 |
|    100000 |        1000 |       33793138 (~0.03 s) |        0 |     0.00% |     452632 |      6049 |
|    100000 |       10000 |      303591040 (~0.30 s) |        0 |     0.00% |    4950754 |     64905 |
|    100000 |       50000 |     1074424046 (~1.07 s) |    20000 |    40.00% |   31950624 |    399489 |
|    100000 |      100000 |     1174897948 (~1.17 s) |    70000 |    70.00% |   63949568 |    799478 |
*/
func BenchmarkPoolPopCombined(b *testing.B) {
	ctx := context.Background()

	data := randomMany()

	gen := &genString{
		delay: 300 * time.Millisecond,
		data:  data,
	}

	capacities := []int{1000, 10000}
	concurrencyLevels := []int{1000, 10000}

	for _, cap := range capacities {
		for _, conc := range concurrencyLevels {
			cap := cap
			conc := conc

			b.Run("capacity="+strconv.Itoa(cap)+"/concurrency="+strconv.Itoa(conc), func(b *testing.B) {
				pool := New(ctx, cap, gen)
				var timeouts atomic.Int64

				b.ResetTimer()

				for i := 0; i < b.N; i++ {
					var wg sync.WaitGroup
					wg.Add(conc)

					for j := 0; j < conc; j++ {
						time.Sleep(time.Nanosecond * 10)
						go func() {
							defer wg.Done()
							popCtx, cancel := context.WithTimeout(ctx, 1*time.Second)
							defer cancel()

							_, err := pool.Pop(popCtx)
							if err != nil && errors.Is(err, context.DeadlineExceeded) {
								timeouts.Add(1)
							}
						}()
					}

					wg.Wait()
				}

				b.ReportMetric(float64(timeouts.Load()), "timeouts")
			})
		}
	}
}

var (
	MAX = 10000
	// ttl         = time.Minute * 5
	minV        = 4
	maxV        = 10
	charset     = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	MAX_RETRIES = 1
)

func randomMany() []string {
	if maxV < minV {
		minV, maxV = maxV, minV
	}
	length := rand.Intn(maxV-minV+1) + minV

	res := make([]string, 0, MAX)
	for range MAX {
		res = append(res, randomString(length))
	}

	return res
}

func randomString(length int) string {
	b := make([]byte, 0, length)
	for range length {
		b = append(b, charset[rand.Intn(len(charset))])
	}
	return string(b)
}
