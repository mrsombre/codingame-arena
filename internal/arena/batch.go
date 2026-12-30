package arena

import (
	"sort"
	"sync"
	"sync/atomic"
)

func RunMatches(options BatchOptions, runMatch func(simulationID int, seed int64) MatchResult) []MatchResult {
	workers := max(min(options.Parallel, options.Simulations), 1)

	var counter atomic.Uint64
	results := make(chan MatchResult, options.Simulations)

	var wg sync.WaitGroup
	var workerPanic any
	var panicMu sync.Mutex

	for range workers {
		wg.Go(func() {
			defer func() {
				if recovered := recover(); recovered != nil {
					panicMu.Lock()
					workerPanic = recovered
					panicMu.Unlock()
				}
			}()
			for {
				id := int(counter.Add(1) - 1)
				if id >= options.Simulations {
					return
				}
				seed := deriveSeed(options.Seed, uint64(id), options.SeedIncrement)
				results <- runMatch(id, seed)
			}
		})
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	all := make([]MatchResult, 0, options.Simulations)
	for result := range results {
		all = append(all, result)
		if options.Progress != nil {
			options.Progress(len(all), options.Simulations)
		}
	}

	if workerPanic != nil {
		panic(workerPanic)
	}

	sort.Slice(all, func(i, j int) bool {
		return all[i].SimulationID() < all[j].SimulationID()
	})
	return all
}

func deriveSeed(base int64, offset uint64, seedIncrement int64) int64 {
	seed := int64(uint64(base) + offset*uint64(seedIncrement))
	if offset%2 == 1 {
		seed = -seed
	}
	return seed
}
