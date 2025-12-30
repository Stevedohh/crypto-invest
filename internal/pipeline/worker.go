package pipeline

import (
	"context"
	"math"
	"time"

	"crypto-arbitrage/internal/domain"
)

type Worker struct {
	id        int
	input     <-chan domain.Ticker
	output    chan<- domain.ArbitrageSpread
	state     map[string]map[domain.ExchangeKey]domain.Ticker
	minSpread float64
	maxSpread float64
}

func NewWorker(id int, input <-chan domain.Ticker, output chan<- domain.ArbitrageSpread, minSpread, maxSpread float64) *Worker {
	return &Worker{
		id:        id,
		input:     input,
		output:    output,
		state:     make(map[string]map[domain.ExchangeKey]domain.Ticker),
		minSpread: minSpread,
		maxSpread: maxSpread,
	}
}

func (w *Worker) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case ticker, ok := <-w.input:
			if !ok {
				return
			}
			key := domain.ExchangeKey{Exchange: ticker.Exchange, ExchangeType: ticker.ExchangeType}

			if w.state[ticker.Symbol] == nil {
				w.state[ticker.Symbol] = make(map[domain.ExchangeKey]domain.Ticker)
			}
			w.state[ticker.Symbol][key] = ticker

			if spread := w.calculateSpread(ticker.Symbol); spread != nil {
				if spread.SpreadPercentage >= w.minSpread && spread.SpreadPercentage <= w.maxSpread {
					select {
					case w.output <- *spread:
					default:
					}
				}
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
