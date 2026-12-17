package updates

import (
	"context"
	"github.com/tauweb/gotelegrambotapi/models"
	"sync"
)

// runBatch serializes each key and waits for all workers before checkpointing.
func runBatch(ctx context.Context, batch []*models.Update, o PollOptions, h Handler) []error {
	groups := map[int64][]int{}
	var keys []int64
	for i, u := range batch {
		k := o.WorkerKey(u)
		if _, ok := groups[k]; !ok {
			keys = append(keys, k)
		}
		groups[k] = append(groups[k], i)
	}
	results := make([]error, len(batch))
	jobs := make(chan []int, len(keys))
	for _, k := range keys {
		jobs <- groups[k]
	}
	close(jobs)
	var wg sync.WaitGroup
	for range min(o.Workers, len(keys)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for group := range jobs {
				for _, i := range group {
					if ctx.Err() != nil {
						return
					}
					if err := h(ctx, batch[i]); err != nil {
						results[i] = err
						break
					}
				}
			}
		}()
	}
	wg.Wait()
	return results
}
