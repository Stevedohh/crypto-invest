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
)

type SocketAdapter struct {
	cfg    AdapterConfig
	client *wsconn.Client
	router *wsconn.Router
	output *exchange.OutputChannel

	msgID     atomic.Int64
	symbols   []string
	symbolsMu sync.RWMutex

	denormalizeSymbol func(string) string
}

func NewSocketAdapter(cfg AdapterConfig) *SocketAdapter {
	output := exchange.NewOutputChannel(cfg.BufferSize)
	router := wsconn.NewRouter(ExtractChannelForType(cfg.TickerType))

	var normalizer SymbolNormalizerFunc
	var denormalizer func(string) string

	if cfg.ExchangeType == domain.Spot {
		normalizer = NormalizeSpotSymbol
		denormalizer = DenormalizeSpotSymbol
	} else {
		normalizer = NormalizeFuturesSymbol
		denormalizer = DenormalizeFuturesSymbol
	}

	router.Register(NewTickerHandler(cfg.TickerType, cfg.ExchangeType, output, normalizer))

	return &SocketAdapter{
		cfg:               cfg,
		router:            router,
		output:            output,
		denormalizeSymbol: denormalizer,
	}
}

func (a *SocketAdapter) Exchange() string {
	return ExchangeName
}

func (a *SocketAdapter) Type() domain.ExchangeType {
	return a.cfg.ExchangeType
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

	return a.client.Connect(ctx)
}

func (a *SocketAdapter) Subscribe(symbols []string) error {
	a.symbolsMu.Lock()
	a.symbols = append(a.symbols, symbols...)
	a.symbolsMu.Unlock()

	for _, symbol := range symbols {
		if err := a.sendSubscription("SUBSCRIBE", symbol); err != nil {
			return err
		}
		time.Sleep(SubscribeDelay)
	}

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

func (a *SocketAdapter) Stream() <-chan domain.Ticker {
	return a.output.Chan()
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

	for _, symbol := range symbols {
		if err := a.sendSubscription("SUBSCRIBE", symbol); err != nil {
			return err
		}
		time.Sleep(SubscribeDelay)
	}

	return nil
}

var _ exchange.TickerStreamAdapter = (*SocketAdapter)(nil)
