package gate

import (
	"context"
	"sync"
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

	symbols   []string
	symbolsMu sync.RWMutex
}

func NewSocketAdapter(cfg AdapterConfig) *SocketAdapter {
	output := exchange.NewOutputChannel(cfg.BufferSize)
	router := wsconn.NewRouter(ExtractChannel)
	router.Register(NewTickerHandler(cfg.TickerChan, cfg.ExchangeType, output))

	return &SocketAdapter{
		cfg:    cfg,
		router: router,
		output: output,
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

	return a.sendSubscription("subscribe", symbols)
}

func (a *SocketAdapter) Unsubscribe(symbols []string) error {
	return a.sendSubscription("unsubscribe", symbols)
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

	return a.sendSubscription("subscribe", symbols)
}

var _ exchange.TickerStreamAdapter = (*SocketAdapter)(nil)
