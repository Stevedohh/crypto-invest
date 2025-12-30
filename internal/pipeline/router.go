package pipeline

import (
	"context"

	"crypto-arbitrage/internal/domain"
)

type Router struct {
	numWorkers  int
	workerChans []chan domain.Ticker
}

func NewRouter(numWorkers int, workerChans []chan domain.Ticker) *Router {
	return &Router{
		numWorkers:  numWorkers,
		workerChans: workerChans,
	}
}

func (r *Router) Run(ctx context.Context, input <-chan domain.Ticker) {
	for {
		select {
		case <-ctx.Done():
			return
		case ticker, ok := <-input:
			if !ok {
				return
			}
			idx := fnv32(ticker.Symbol) % uint32(r.numWorkers)
			select {
			case r.workerChans[idx] <- ticker:
			default:
			}
		}
	}
}

func fnv32(s string) uint32 {
	h := uint32(2166136261)
	for i := 0; i < len(s); i++ {
		h *= 16777619
		h ^= uint32(s[i])
	}
	return h
}
