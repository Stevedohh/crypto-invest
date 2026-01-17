package wsconn

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

type Metrics struct {
	MessagesReceived atomic.Uint64
	MessagesDropped  atomic.Uint64
	ReconnectCount   atomic.Uint64
	LastMessageTime  atomic.Int64
}

type Config struct {
	URL          string
	URLProvider  func() (string, error)
	PingInterval time.Duration
	PingBuilder  func() any
	OnMessage    func([]byte)
	OnReconnect  func() error
	OnDisconnect func()
	MaxReconnect int
	Logger       *zap.Logger
}

type Client struct {
	cfg     Config
	conn    *websocket.Conn
	mu      sync.RWMutex
	done    chan struct{}
	closed  atomic.Bool
	metrics Metrics
	ctx     context.Context
	cancel  context.CancelFunc
	logger  *zap.Logger
}

func NewClient(cfg Config) *Client {
	if cfg.PingInterval == 0 {
		cfg.PingInterval = 30 * time.Second
	}
	logger := cfg.Logger
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Client{
		cfg:    cfg,
		done:   make(chan struct{}),
		logger: logger,
	}
}

func (c *Client) Connect(ctx context.Context) error {
	c.ctx, c.cancel = context.WithCancel(ctx)

	if err := c.dial(); err != nil {
		return err
	}

	go c.readLoop()
	go c.pingLoop()

	return nil
}

func (c *Client) dial() error {
	url := c.cfg.URL
	if c.cfg.URLProvider != nil {
		var err error
		url, err = c.cfg.URLProvider()
		if err != nil {
			return err
		}
		c.cfg.URL = url
	}

	conn, _, err := websocket.DefaultDialer.DialContext(c.ctx, url, nil)
	if err != nil {
		return err
	}

	c.mu.Lock()
	c.conn = conn
	c.mu.Unlock()

	c.logger.Debug("websocket connected", zap.String("url", url))

	return nil
}

func (c *Client) Send(msg any) error {
	c.mu.RLock()
	conn := c.conn
	c.mu.RUnlock()

	if conn == nil {
		return websocket.ErrCloseSent
	}

	c.mu.Lock()
	err := c.conn.WriteJSON(msg)
	c.mu.Unlock()

	return err
}

func (c *Client) SendRaw(data []byte) error {
	c.mu.RLock()
	conn := c.conn
	c.mu.RUnlock()

	if conn == nil {
		return websocket.ErrCloseSent
	}

	c.mu.Lock()
	err := c.conn.WriteMessage(websocket.TextMessage, data)
	c.mu.Unlock()

	return err
}

func (c *Client) Close() error {
	if c.closed.Swap(true) {
		return nil
	}

	close(c.done)
	if c.cancel != nil {
		c.cancel()
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func (c *Client) Metrics() *Metrics {
	return &c.metrics
}

func (c *Client) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.conn != nil && !c.closed.Load()
}

func (c *Client) pingLoop() {
	if c.cfg.PingBuilder == nil {
		return
	}

	ticker := time.NewTicker(c.cfg.PingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-c.ctx.Done():
			return
		case <-c.done:
			return
		case <-ticker.C:
			msg := c.cfg.PingBuilder()
			if err := c.Send(msg); err != nil {
				c.logger.Warn("ping failed", zap.Error(err))
			}
		}
	}
}

func (c *Client) readLoop() {
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-c.done:
			return
		default:
			c.mu.RLock()
			conn := c.conn
			c.mu.RUnlock()

			if conn == nil {
				time.Sleep(100 * time.Millisecond)
				continue
			}

			_, data, err := conn.ReadMessage()
			if err != nil {
				if c.closed.Load() {
					return
				}

				if c.cfg.OnDisconnect != nil {
					c.cfg.OnDisconnect()
				}

				c.reconnect()
				continue
			}

			c.metrics.MessagesReceived.Add(1)
			c.metrics.LastMessageTime.Store(time.Now().UnixMilli())

			if c.cfg.OnMessage != nil {
				c.cfg.OnMessage(data)
			}
		}
	}
}

func (c *Client) reconnect() {
	if c.closed.Load() {
		return
	}

	backoff := time.Second
	maxBackoff := 30 * time.Second
	attempts := 0

	for {
		select {
		case <-c.ctx.Done():
			return
		case <-c.done:
			return
		default:
		}

		if c.cfg.MaxReconnect > 0 && attempts >= c.cfg.MaxReconnect {
			c.logger.Error("max reconnect attempts reached", zap.Int("attempts", c.cfg.MaxReconnect))
			return
		}

		attempts++
		c.metrics.ReconnectCount.Add(1)

		c.logger.Info("reconnecting", zap.Int("attempt", attempts), zap.Duration("backoff", backoff))

		c.mu.Lock()
		if c.conn != nil {
			_ = c.conn.Close()
			c.conn = nil
		}
		c.mu.Unlock()

		select {
		case <-time.After(backoff):
		case <-c.ctx.Done():
			return
		case <-c.done:
			return
		}

		if err := c.dial(); err != nil {
			c.logger.Warn("reconnect dial failed", zap.Error(err))
			backoff = min(backoff*2, maxBackoff)
			continue
		}

		if c.cfg.OnReconnect != nil {
			if err := c.cfg.OnReconnect(); err != nil {
				c.logger.Error("reconnect callback failed", zap.Error(err))
				backoff = min(backoff*2, maxBackoff)
				continue
			}
		}

		c.logger.Info("reconnected successfully")
		return
	}
}
