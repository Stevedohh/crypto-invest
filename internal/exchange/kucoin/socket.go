package kucoin

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"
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

	msgID     atomic.Int64
	symbols   []string
	symbolsMu sync.RWMutex

	denormalizeSymbol func(string) string
}

func NewSocketAdapter(cfg AdapterConfig) *SocketAdapter {
	router := wsconn.NewRouter(ExtractChannelForType(cfg.TickerType))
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
		adapter.denormalizeSymbol = DenormalizeSpotSymbol
		router.Register(adapter.spotHandler)
	} else {
		adapter.futHandler = NewFuturesTickerHandler(logger)
		adapter.denormalizeSymbol = DenormalizeFuturesSymbol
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

	subscribed := 0
	for _, symbol := range symbols {
		if err := a.sendSubscription("SUBSCRIBE", symbol); err != nil {
			a.logger.Error("subscribe failed",
				zap.String("symbol", symbol),
				zap.Error(err),
			)
			return err
		}
		subscribed++
		time.Sleep(SubscribeDelay)
	}

	a.logger.Info("subscribed to symbols",
		zap.String("exchange", ExchangeName),
		zap.String("type", string(a.cfg.ExchangeType)),
		zap.Int("count", subscribed),
		zap.Int("total", len(a.symbols)),
	)

	return nil
}

func (a *SocketAdapter) Unsubscribe(symbols []string) error {
	for _, symbol := range symbols {
		if err := a.sendSubscription("UNSUBSCRIBE", symbol); err != nil {
			return err
		}
		time.Sleep(SubscribeDelay)
	}
	return nil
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
		"id":   strconv.FormatInt(a.msgID.Add(1), 10),
		"type": "ping",
	}
}

func (a *SocketAdapter) sendSubscription(action, symbol string) error {
	rawSymbol := a.denormalizeSymbol(symbol)

	msg := map[string]any{
		"id":        strconv.FormatInt(a.msgID.Add(1), 10),
		"action":    action,
		"channel":   "ticker",
		"tradeType": a.cfg.TradeType,
		"symbol":    rawSymbol,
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

	for _, symbol := range symbols {
		if err := a.sendSubscription("SUBSCRIBE", symbol); err != nil {
			return err
		}
		time.Sleep(SubscribeDelay)
	}

	return nil
}

var _ exchange.TickerStreamAdapter = (*SocketAdapter)(nil)
