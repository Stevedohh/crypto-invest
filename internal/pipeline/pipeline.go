package pipeline

import (
	"context"
	"sync"

	"crypto-arbitrage/internal/config"
	"crypto-arbitrage/internal/domain"
	"crypto-arbitrage/internal/exchange"
)

type Pipeline struct {
	cfg            *config.Config
	tickerChan     chan domain.Ticker
	alertChan      chan domain.ArbitrageSpread
	workerChans    []chan domain.Ticker
	router         *Router
	workers        []*Worker
	adapters       []exchange.PriceStreamAdapter
	symbolFetchers []exchange.SymbolProvider
}

func NewPipeline(cfg *config.Config) *Pipeline {
	tickerChan := make(chan domain.Ticker, cfg.MainChannelBuffer)
	alertChan := make(chan domain.ArbitrageSpread, cfg.AlertChanBuffer)

	workerChans := make([]chan domain.Ticker, cfg.NumWorkers)
	workers := make([]*Worker, cfg.NumWorkers)

	for i := 0; i < cfg.NumWorkers; i++ {
		workerChans[i] = make(chan domain.Ticker, cfg.WorkerChanBuffer)
		workers[i] = NewWorker(i, workerChans[i], alertChan, cfg.MinSpreadPercent, cfg.MaxSpreadPercent)
	}

	router := NewRouter(cfg.NumWorkers, workerChans)

	return &Pipeline{
		cfg:         cfg,
		tickerChan:  tickerChan,
		alertChan:   alertChan,
		workerChans: workerChans,
		router:      router,
		workers:     workers,
	}
}

func (p *Pipeline) RegisterAdapter(adapter exchange.PriceStreamAdapter) {
	p.adapters = append(p.adapters, adapter)
}

func (p *Pipeline) RegisterSymbolFetcher(fetcher exchange.SymbolProvider) {
	p.symbolFetchers = append(p.symbolFetchers, fetcher)
}

func (p *Pipeline) TickerChannel() chan<- domain.Ticker {
	return p.tickerChan
}

func (p *Pipeline) AlertChannel() <-chan domain.ArbitrageSpread {
	return p.alertChan
}

func (p *Pipeline) FetchAndSubscribe(ctx context.Context) error {
	symbolsByAdapter := make(map[string][]string)

	for _, fetcher := range p.symbolFetchers {
		symbols, err := fetcher.FetchSymbols(ctx)
		if err != nil {
			return err
		}
		key := fetcher.Exchange() + ":" + string(fetcher.Type())
		symbolsByAdapter[key] = symbols
	}

	for _, adapter := range p.adapters {
		key := adapter.Exchange() + ":" + string(adapter.Type())
		symbols, ok := symbolsByAdapter[key]
		if !ok || len(symbols) == 0 {
			continue
		}
		if err := adapter.Subscribe(symbols); err != nil {
			return err
		}
	}

	return nil
}

func (p *Pipeline) Run(ctx context.Context) {
	var wg sync.WaitGroup

	for _, adapter := range p.adapters {
		wg.Add(1)
		go func(a exchange.PriceStreamAdapter) {
			defer wg.Done()
			p.forwardTickers(ctx, a.Stream())
		}(adapter)
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		p.router.Run(ctx, p.tickerChan)
	}()

	for _, worker := range p.workers {
		wg.Add(1)
		go func(w *Worker) {
			defer wg.Done()
			w.Run(ctx)
		}(worker)
	}

	wg.Wait()
}

func (p *Pipeline) forwardTickers(ctx context.Context, stream <-chan domain.Ticker) {
	for {
		select {
		case <-ctx.Done():
			return
		case ticker, ok := <-stream:
			if !ok {
				return
			}
			select {
			case p.tickerChan <- ticker:
			default:
			}
		}
	}
}

func (p *Pipeline) Close() {
	for _, adapter := range p.adapters {
		_ = adapter.Close()
	}
	close(p.tickerChan)
	for _, ch := range p.workerChans {
		close(ch)
	}
	close(p.alertChan)
}
