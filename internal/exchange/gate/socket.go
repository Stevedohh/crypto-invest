package gate

import (
	"context"
	"sync"
	"time"

	"crypto-arbitrage/internal/domain"
	"crypto-arbitrage/internal/exchange"
	"crypto-arbitrage/internal/exchange/wsconn"

	"go.uber.org/zap"
)

type SocketAdapter struct {
	cfg         AdapterConfig
	client      *wsconn.Client
	router      *wsconn.Router
	spotHandler *SpotTickerHandler
	futHandler  *FuturesTickerHandler
	logger      *zap.Logger

	symbols   []string
	symbolsMu sync.RWMutex
}

func NewSocketAdapter(cfg AdapterConfig) *SocketAdapter {
	router := wsconn.NewRouter(ExtractChannel)
	logger := cfg.Logger
	if logger == nil {
		logger = zap.NewNop()
	}

	adapter := &SocketAdapter{
		cfg:    cfg,
		router: router,
		logger: logger,
	}

	if cfg.ExchangeType == domain.Spot {
		adapter.spotHandler = NewSpotTickerHandler(logger)
		router.Register(adapter.spotHandler)
	} else {
		adapter.futHandler = NewFuturesTickerHandler(logger)
		router.Register(adapter.futHandler)
	}

	return adapter
}

func (a *SocketAdapter) Exchange() string {
	return ExchangeName
}

func (a *SocketAdapter) Type() domain.ExchangeType {
	return a.cfg.ExchangeType
}

func (a *SocketAdapter) SetSink(sink *exchange.TickerSink) {
	if a.spotHandler != nil {
		a.spotHandler.SetSink(sink)
	}
	if a.futHandler != nil {
		a.futHandler.SetSink(sink)
	}
}

func (a *SocketAdapter) Connect(ctx context.Context) error {
	a.client = wsconn.NewClient(wsconn.Config{
		URL:          a.cfg.WSURL,
		PingInterval: PingInterval,
		PingBuilder:  a.buildPing,
		OnMessage:    a.router.Route,
		OnReconnect:  a.resubscribe,
		Logger:       a.cfg.Logger,
	})

	if err := a.client.Connect(ctx); err != nil {
		return err
	}

	a.logger.Info("websocket connected",
		zap.String("exchange", ExchangeName),
		zap.String("type", string(a.cfg.ExchangeType)),
		zap.String("url", a.cfg.WSURL),
	)

	return nil
}

func (a *SocketAdapter) Subscribe(symbols []string) error {
	a.symbolsMu.Lock()
	a.symbols = append(a.symbols, symbols...)
	a.symbolsMu.Unlock()

	if err := a.sendSubscription("subscribe", symbols); err != nil {
		a.logger.Error("subscribe failed",
			zap.Int("count", len(symbols)),
			zap.Error(err),
		)
		return err
	}

	a.logger.Info("subscribed to symbols",
		zap.String("exchange", ExchangeName),
		zap.String("type", string(a.cfg.ExchangeType)),
		zap.Int("count", len(symbols)),
		zap.Int("total", len(a.symbols)),
	)

	return nil
}

func (a *SocketAdapter) Unsubscribe(symbols []string) error {
	return a.sendSubscription("unsubscribe", symbols)
}

func (a *SocketAdapter) Close() error {
	if a.client != nil {
		return a.client.Close()
	}
	return nil
}

func (a *SocketAdapter) RegisterHandler(handler wsconn.MessageHandler) {
	a.router.Register(handler)
}

func (a *SocketAdapter) buildPing() any {
	return map[string]any{
		"time":    time.Now().Unix(),
		"channel": a.cfg.PingChan,
	}
}

func (a *SocketAdapter) sendSubscription(event string, symbols []string) error {
	rawSymbols := make([]string, len(symbols))
	for i, s := range symbols {
		rawSymbols[i] = DenormalizeSymbol(s)
	}

	msg := map[string]any{
		"time":    time.Now().Unix(),
		"channel": a.cfg.TickerChan,
		"event":   event,
		"payload": rawSymbols,
	}

	return a.client.Send(msg)
}

func (a *SocketAdapter) resubscribe() error {
	a.symbolsMu.RLock()
	symbols := make([]string, len(a.symbols))
	copy(symbols, a.symbols)
	a.symbolsMu.RUnlock()

	if len(symbols) == 0 {
		return nil
	}

	a.logger.Info("resubscribing after reconnect",
		zap.String("exchange", ExchangeName),
		zap.String("type", string(a.cfg.ExchangeType)),
		zap.Int("count", len(symbols)),
	)

	return a.sendSubscription("subscribe", symbols)
}

var _ exchange.TickerStreamAdapter = (*SocketAdapter)(nil)
