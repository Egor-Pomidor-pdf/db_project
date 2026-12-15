package bus

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/Egor-Pomidor-pdf/db_project/common/kafkaconfig"
)

func testConsumer(handle Handler) *Consumer {
	cfg := kafkaconfig.Consumer{
		Reader:       kafkaconfig.Reader{RetryDelay: time.Second},
		WorkersCount: 2, WorkerQueueSize: 1, MaxInFlight: 4,
		InitialBackoff: time.Millisecond, MaxBackoff: time.Second,
		MaxRetries: 3, MaxDLQRetries: 2,
	}
	return NewConsumer(nil, cfg, kafkaconfig.Subscription{Topic: "orders", DLQ: "orders.dlq"}, handle)
}

func startWorkers(ctx context.Context, c *Consumer) []chan task {
	workers := make([]chan task, c.cfg.WorkersCount)
	for i := range workers {
		workers[i] = make(chan task, c.cfg.WorkerQueueSize)
		go c.worker(ctx, workers[i])
	}
	return workers
}

func TestWatermarkWaitsForEarlierOffsetsAndPreservesKeyOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		release := make(chan struct{})
		started := make(chan int64, 3)
		c := testConsumer(func(ctx context.Context, m kafka.Message) error {
			started <- m.Offset
			if m.Offset == 10 {
				select {
				case <-release:
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			return nil
		})
		workers := startWorkers(ctx, c)
		in := make(chan kafka.Message, 3)
		var commits []int64
		go c.dispatch(ctx, in, workers, func(next int64) error {
			commits = append(commits, next)
			return nil
		})
		in <- kafka.Message{Offset: 10, Key: []byte("a")}
		synctest.Wait()
		in <- kafka.Message{Offset: 11, Key: []byte("b")}
		in <- kafka.Message{Offset: 14, Key: []byte("a")}
		synctest.Wait()
		if len(started) != 2 || <-started != 10 || <-started != 11 || len(commits) != 0 {
			t.Fatalf("expected 11 to finish while 10 blocks 14 and all commits, commits=%v", commits)
		}
		close(release)
		synctest.Wait()
		if len(started) != 1 || <-started != 14 || !slices.Equal(commits, []int64{12, 15}) {
			t.Fatalf("expected next offsets 12 and 15, got %v", commits)
		}
	})
}

func TestPartitionWindowAndCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		c := testConsumer(func(ctx context.Context, m kafka.Message) error {
			if m.Partition == 0 && m.Offset == 0 {
				<-ctx.Done()
				return ctx.Err()
			}
			return nil
		})
		workers := startWorkers(ctx, c)
		slow := make(chan kafka.Message, 5)
		fast := make(chan kafka.Message, 1)
		var blocked, ready int64
		go c.dispatch(ctx, slow, workers, func(next int64) error { blocked = next; return nil })
		go c.dispatch(ctx, fast, workers, func(next int64) error { ready = next; return nil })
		slow <- kafka.Message{Offset: 0, Key: []byte("a")}
		for i := int64(1); i < 5; i++ {
			slow <- kafka.Message{Offset: i, Key: []byte("b")}
		}
		fast <- kafka.Message{Partition: 1, Offset: 9, Key: []byte("b")}
		synctest.Wait()
		if len(slow) != 1 || blocked != 0 || ready != 10 {
			t.Fatalf("pending input=%d blocked=%d ready=%d", len(slow), blocked, ready)
		}
		cancel()
		synctest.Wait()
		if blocked != 0 {
			t.Fatal("cancellation advanced the watermark")
		}
	})
}

func TestFullWorkerQueueDoesNotBlockShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		c := testConsumer(func(ctx context.Context, _ kafka.Message) error {
			<-ctx.Done()
			return ctx.Err()
		})
		workers := startWorkers(ctx, c)
		in := make(chan kafka.Message, 4)
		go c.dispatch(ctx, in, workers, func(int64) error {
			t.Error("unexpected commit")
			return nil
		})
		for i := range 4 {
			in <- kafka.Message{Offset: int64(i)}
		}
		synctest.Wait()
		if len(workers[0]) != 1 || len(in) != 1 {
			t.Fatal("expected blocked dispatch with a full queue")
		}
		cancel()
	})
}

type dlqFunc func(context.Context, ...kafka.Message) error

func (f dlqFunc) WriteMessages(ctx context.Context, msgs ...kafka.Message) error {
	return f(ctx, msgs...)
}

func (dlqFunc) Close() error { return nil }

func TestRetryDLQAndCommitWithoutRepeatingHandler(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var calls []string
		c := testConsumer(func(context.Context, kafka.Message) error {
			calls = append(calls, "handle")
			return errors.New("failed")
		})
		if c.dlq.(*kafka.Writer).MaxAttempts != c.cfg.MaxDLQRetries {
			t.Fatal("missing DLQ retry budget")
		}
		c.dlq = dlqFunc(func(_ context.Context, msgs ...kafka.Message) error {
			calls = append(calls, "dlq")
			m := msgs[0]
			if string(m.Value) != "raw" || string(m.Key) != "key" || Kind(m) != "event" ||
				string(m.Headers[1].Value) != "orders" || string(m.Headers[2].Value) != "3" ||
				string(m.Headers[3].Value) != "20" || string(m.Headers[4].Value) != "failed" {
				t.Errorf("incorrect DLQ message: %+v", m)
			}
			if len(calls) == 4 {
				return errors.New("DLQ unavailable")
			}
			return nil
		})
		workers := startWorkers(ctx, c)
		in := make(chan kafka.Message, 1)
		go c.dispatch(ctx, in, workers, func(next int64) error {
			calls = append(calls, "commit")
			if next != 21 {
				t.Errorf("committed %d", next)
			}
			if len(calls) == 6 {
				return errors.New("commit failed")
			}
			return nil
		})
		in <- kafka.Message{Partition: 3, Offset: 20, Key: []byte("key"), Value: []byte("raw"),
			Headers: []kafka.Header{{Key: "event_type", Value: []byte("event")}}}
		time.Sleep(3 * time.Second)
		synctest.Wait()
		if !slices.Equal(calls, []string{"handle", "handle", "handle", "dlq", "dlq", "commit", "commit"}) {
			t.Fatalf("calls=%v", calls)
		}
	})
}

func TestRejectNeverAcknowledgesFailedDLQ(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		attempts := 0
		c := testConsumer(func(context.Context, kafka.Message) error {
			attempts++
			return Reject(errors.New("invalid"))
		})
		c.dlq = dlqFunc(func(context.Context, ...kafka.Message) error {
			cancel()
			return errors.New("unavailable")
		})
		if c.process(ctx, kafka.Message{}) || attempts != 1 {
			t.Fatalf("rejected message acknowledged or retried, attempts=%d", attempts)
		}
	})
}
