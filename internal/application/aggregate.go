package application

import (
	"bufio"
	"fmt"
	"io"
	"station-stats/internal/domain"
	"sync"
)

type Parser func(string) (string, int, error)
type Report map[string]domain.Statistics
type reading struct {
	name  string
	value int
}

// Aggregate bounds queued input batches while each worker owns an independent map.
func Aggregate(source io.Reader, parse Parser, workers int) (Report, error) {
	if workers < 1 || workers > 64 {
		return nil, fmt.Errorf("workers must be between 1 and 64")
	}
	const batchSize = 2048
	jobs := make(chan []reading, workers)
	results := make([]Report, workers)
	var wg sync.WaitGroup
	for i := range workers {
		wg.Go(func() {
			partial := make(Report)
			for batch := range jobs {
				for _, sample := range batch {
					stats := partial[sample.name]
					stats.Observe(sample.value)
					partial[sample.name] = stats
				}
			}
			results[i] = partial
		})
	}
	err := func() error {
		defer close(jobs)
		scanner := bufio.NewScanner(source)
		scanner.Buffer(make([]byte, 256), 256)
		batch := make([]reading, 0, batchSize)
		var line int64
		for scanner.Scan() {
			line++
			name, value, err := parse(scanner.Text())
			if err != nil {
				return fmt.Errorf("line %d: %w", line, err)
			}
			batch = append(batch, reading{name, value})
			if len(batch) == cap(batch) {
				jobs <- batch
				batch = make([]reading, 0, batchSize)
			}
		}
		if err := scanner.Err(); err != nil {
			return fmt.Errorf("line %d: %w", line+1, err)
		}
		if len(batch) > 0 {
			jobs <- batch
		}
		return nil
	}()
	wg.Wait()
	if err != nil {
		return nil, err
	}
	merged := results[0]
	for _, partial := range results[1:] {
		for name, stats := range partial {
			total := merged[name]
			total.Merge(stats)
			merged[name] = total
		}
	}
	return merged, nil
}
