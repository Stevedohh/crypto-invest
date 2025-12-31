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
	sink           *exchange.TickerSink
	alertChan      chan domain.ArbitrageSpread
	workers        []*Worker
	adapters       []exchange.PriceStreamAdapter
	symbolFetchers []exchange.SymbolProvider
}

func NewPipeline(cfg *config.Config) *Pipeline {
	alertChan := make(chan domain.ArbitrageSpread, cfg.AlertChanBuffer)
	sink := exchange.NewTickerSink(cfg.NumWorkers, uint64(cfg.WorkerChanBuffer))

	workers := make([]*Worker, cfg.NumWorkers)
	for i := 0; i < cfg.NumWorkers; i++ {
		workers[i] = NewWorker(i, sink.Shard(i), alertChan, cfg.MinSpreadPercent, cfg.MaxSpreadPercent, cfg.BatchSize)
	}

	return &Pipeline{
		cfg:       cfg,
		sink:      sink,
		alertChan: alertChan,
		workers:   workers,
	}
}

func (p *Pipeline) RegisterAdapter(adapter exchange.PriceStreamAdapter) {
	adapter.SetSink(p.sink)
	p.adapters = append(p.adapters, adapter)
}

func (p *Pipeline) RegisterSymbolFetcher(fetcher exchange.SymbolProvider) {
	p.symbolFetchers = append(p.symbolFetchers, fetcher)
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

	for _, worker := range p.workers {
		wg.Add(1)
		go func(w *Worker) {
			defer wg.Done()
			w.Run(ctx)
		}(worker)
	}

	wg.Wait()
}

func (p *Pipeline) Close() {
	for _, adapter := range p.adapters {
		_ = adapter.Close()
	}
	close(p.alertChan)
}
