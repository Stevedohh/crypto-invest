package pool

import (
	"sync"

	"crypto-arbitrage/internal/domain"
)

var tickerPool = sync.Pool{
	New: func() any {
		return &domain.Ticker{}
	},
}

func GetTicker() *domain.Ticker {
	return tickerPool.Get().(*domain.Ticker)
}

func PutTicker(t *domain.Ticker) {
	if t == nil {
		return
	}
	*t = domain.Ticker{}
	tickerPool.Put(t)
}
