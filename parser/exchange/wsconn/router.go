package wsconn

import (
	"log"
	"sync"
)

type MessageHandler interface {
	Channel() string
	Handle(data []byte) error
}

type ChannelExtractor func(data []byte) string

type Router struct {
	handlers  map[string]MessageHandler
	extractor ChannelExtractor
	mu        sync.RWMutex
	debug     bool
}

func NewRouter(extractor ChannelExtractor) *Router {
	return &Router{
		handlers:  make(map[string]MessageHandler),
		extractor: extractor,
	}
}

func (r *Router) SetDebug(debug bool) {
	r.debug = debug
}

func (r *Router) Register(handler MessageHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.handlers[handler.Channel()] = handler
}

func (r *Router) Unregister(channel string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.handlers, channel)
}

func (r *Router) Route(data []byte) {
	channel := r.extractor(data)
	if channel == "" {
		if r.debug {
			log.Printf("[router] could not extract channel from message: %s", string(data))
		}
		return
	}

	r.mu.RLock()
	handler, ok := r.handlers[channel]
	r.mu.RUnlock()

	if !ok {
		if r.debug {
			log.Printf("[router] no handler for channel: %s", channel)
		}
		return
	}

	if err := handler.Handle(data); err != nil {
		if r.debug {
			log.Printf("[router] handler error for channel %s: %v", channel, err)
		}
	}
}

func (r *Router) HasHandler(channel string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.handlers[channel]
	return ok
}

func (r *Router) Channels() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	channels := make([]string, 0, len(r.handlers))
	for ch := range r.handlers {
		channels = append(channels, ch)
	}
	return channels
}
