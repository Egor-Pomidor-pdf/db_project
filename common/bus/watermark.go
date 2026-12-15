package bus

import (
	"context"
	"hash/fnv"
	"log/slog"

	"github.com/segmentio/kafka-go"
)

// One dispatcher owns each partition's watermark. Track actual fetch order:
// offsets can have gaps after compaction or transaction control records.
type watermark struct {
	pending []int64
	done    map[int64]bool
}

func (w *watermark) track(offset int64) {
	w.pending = append(w.pending, offset)
}

func (w *watermark) markDone(offset int64) (next int64, advanced bool) {
	w.done[offset] = true
	for len(w.pending) > 0 && w.done[w.pending[0]] {
		head := w.pending[0]
		delete(w.done, head)
		w.pending = w.pending[1:]
		next, advanced = head+1, true // Kafka stores the next offset to fetch.
	}
	return next, advanced
}

type task struct {
	msg  kafka.Message
	done chan<- int64
}

func workerID(key []byte, partition, count int) int {
	if len(key) == 0 {
		return partition % count
	}
	h := fnv.New32a()
	_, _ = h.Write(key)
	return int(h.Sum32() % uint32(count))
}

// Keep accepting completions even while the target worker queue is full.
// A stalled head can retain at most MaxInFlight offsets in this partition.
func (c *Consumer) dispatch(ctx context.Context, messages <-chan kafka.Message, workers []chan task, commit func(int64) error) {
	w := watermark{done: make(map[int64]bool)}
	done := make(chan int64, c.cfg.MaxInFlight)
	var target chan task
	var job task
	for ctx.Err() == nil {
		input := messages
		if target != nil || len(w.pending) >= c.cfg.MaxInFlight {
			input = nil
		}
		select {
		case <-ctx.Done():
			return
		case m := <-input:
			w.track(m.Offset)
			target = workers[workerID(c.key(m), m.Partition, len(workers))]
			job = task{msg: m, done: done}
		case target <- job:
			target = nil
			job = task{}
		case offset := <-done:
			next, advanced := w.markDone(offset)
			for advanced && ctx.Err() == nil {
				if err := commit(next); err != nil {
					slog.Warn("commit failed", "topic", c.sub.Topic, "next_offset", next, "error", err)
					wait(ctx, c.cfg.RetryDelay)
					continue
				}
				break
			}
		}
	}
}
