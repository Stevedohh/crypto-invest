package pipeline

import (
	"context"
	"math"
	"runtime"
	"time"

	"crypto-arbitrage/internal/domain"
	"crypto-arbitrage/internal/pkg/pool"
	"crypto-arbitrage/internal/pkg/ringbuffer"
)

type Worker struct {
	id        int
	input     *ringbuffer.MPSC[domain.Ticker]
	output    chan<- domain.ArbitrageSpread
	state     map[string]map[domain.ExchangeKey]domain.Ticker
	minSpread float64
	maxSpread float64
	batchSize int
	batch     []*domain.Ticker
}

func NewWorker(
	id int,
	input *ringbuffer.MPSC[domain.Ticker],
	output chan<- domain.ArbitrageSpread,
	minSpread, maxSpread float64,
	batchSize int,
) *Worker {
	if batchSize <= 0 {
		batchSize = 512
	}
	return &Worker{
		id:        id,
		input:     input,
		output:    output,
		state:     make(map[string]map[domain.ExchangeKey]domain.Ticker),
		minSpread: minSpread,
		maxSpread: maxSpread,
		batchSize: batchSize,
		batch:     make([]*domain.Ticker, batchSize),
	}
}

func (w *Worker) Run(ctx context.Context) {
	runtime.LockOSThread()

	for {
		select {
		case <-ctx.Done():
			return
		default:
			n := w.input.PopBatch(w.batch)
			if n == 0 {
				runtime.Gosched()
				continue
			}

			for i := 0; i < n; i++ {
				ticker := w.batch[i]
				w.processTicker(ticker)
				pool.PutTicker(ticker)
			}
		}
	}
}

func (w *Worker) processTicker(ticker *domain.Ticker) {
	key := domain.ExchangeKey{Exchange: ticker.Exchange, ExchangeType: ticker.ExchangeType}

	if w.state[ticker.Symbol] == nil {
		w.state[ticker.Symbol] = make(map[domain.ExchangeKey]domain.Ticker)
	}
	w.state[ticker.Symbol][key] = *ticker

	if spread := w.calculateSpread(ticker.Symbol); spread != nil {
		if spread.SpreadPercentage >= w.minSpread && spread.SpreadPercentage <= w.maxSpread {
			select {
			case w.output <- *spread:
			default:
			}
		}
	}
}

func (w *Worker) calculateSpread(symbol string) *domain.ArbitrageSpread {
	exchangeMap, exists := w.state[symbol]
	if !exists || len(exchangeMap) < 2 {
		return nil
	}

	var highestBid float64 = -1
	var lowestAsk float64 = math.MaxFloat64
	var sellExchange, buyExchange domain.ExchangeKey

	for key, ticker := range exchangeMap {
		if ticker.Bid > highestBid {
			highestBid = ticker.Bid
			sellExchange = key
		}
		if ticker.Ask < lowestAsk {
			lowestAsk = ticker.Ask
			buyExchange = key
		}
	}

	if sellExchange == buyExchange {
		return nil
	}

	if highestBid <= lowestAsk {
		return nil
	}

	spreadPct := ((highestBid - lowestAsk) / lowestAsk) * 100

	return &domain.ArbitrageSpread{
		Symbol:           symbol,
		BuyExchange:      buyExchange,
		SellExchange:     sellExchange,
		BuyPrice:         lowestAsk,
		SellPrice:        highestBid,
		SpreadPercentage: spreadPct,
		Timestamp:        time.Now().UnixMilli(),
	}
}
