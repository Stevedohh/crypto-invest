package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"crypto-arbitrage/internal/config"
	"crypto-arbitrage/internal/exchange"
	"crypto-arbitrage/internal/exchange/gate"
	"crypto-arbitrage/internal/exchange/kucoin"
	"crypto-arbitrage/internal/output"
	"crypto-arbitrage/internal/pipeline"

	"go.uber.org/zap"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()

	logger, err := output.NewLogger()
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	cfg, err := config.Load(*configPath)
	if err != nil {
		logger.Fatal("failed to load config", zap.Error(err))
	}

	runtime.GOMAXPROCS(cfg.NumWorkers)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	registry := exchange.NewRegistry()
	registry.Register(gate.NewFactory(cfg.MinVolume24h))
	registry.Register(kucoin.NewFactory(cfg.MinVolume24h))

	settings := map[string]exchange.ExchangeSettings{
		"gate":   {SpotEnabled: cfg.Gate.SpotEnabled, FuturesEnabled: cfg.Gate.FuturesEnabled},
		"kucoin": {SpotEnabled: cfg.Kucoin.SpotEnabled, FuturesEnabled: cfg.Kucoin.FuturesEnabled},
	}

	symbolProviders, streamAdapters := registry.GetAdapters(settings, logger)

	p := pipeline.NewPipeline(cfg)

	for _, sp := range symbolProviders {
		p.RegisterSymbolFetcher(sp)
	}

	for _, sa := range streamAdapters {
		p.RegisterAdapter(sa)
		if err := sa.Connect(ctx); err != nil {
			logger.Fatal("connect failed",
				zap.String("exchange", sa.Exchange()),
				zap.String("type", string(sa.Type())),
				zap.Error(err))
		}
	}

	logger.Info("fetching symbols and subscribing...")
	if err := p.FetchAndSubscribe(ctx); err != nil {
		logger.Fatal("fetch and subscribe failed", zap.Error(err))
	}

	tableOut := output.NewTableOutput(p.AlertChannel(), cfg.TableMaxRows, cfg.TableTTL)

	go p.Run(ctx)
	go tableOut.Run(ctx)
	go symbolRefresh(ctx, logger, p, cfg)

	logger.Info("arbitrage system started",
		zap.Int("workers", cfg.NumWorkers),
		zap.Int("batch_size", cfg.BatchSize),
		zap.Int("buffer_size", cfg.WorkerChanBuffer),
		zap.Float64("minSpread", cfg.MinSpreadPercent),
		zap.Float64("maxSpread", cfg.MaxSpreadPercent),
	)

	<-sigChan
	logger.Info("shutting down...")
	cancel()
	time.Sleep(500 * time.Millisecond)
	p.Close()
}

func symbolRefresh(ctx context.Context, logger *zap.Logger, p *pipeline.Pipeline, cfg *config.Config) {
	ticker := time.NewTicker(cfg.SymbolPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			logger.Info("refreshing symbols...")
			if err := p.FetchAndSubscribe(ctx); err != nil {
				logger.Error("symbol refresh failed", zap.Error(err))
			}
		}
	}
}
