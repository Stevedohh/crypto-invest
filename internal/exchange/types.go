package exchange

import (
	"crypto-arbitrage/internal/domain"
	"crypto-arbitrage/internal/pkg/ringbuffer"
)

type SymbolNormalizer func(raw string) string

type SymbolDenormalizer func(normalized string) string

type TickerSink struct {
	shards    []*ringbuffer.MPSC[domain.Ticker]
	numShards uint32
}

func NewTickerSink(numShards int, bufferSize uint64) *TickerSink {
	shards := make([]*ringbuffer.MPSC[domain.Ticker], numShards)
	for i := range shards {
		shards[i] = ringbuffer.NewMPSC[domain.Ticker](bufferSize)
	}
	return &TickerSink{
		shards:    shards,
		numShards: uint32(numShards),
	}
}

func (s *TickerSink) Push(ticker *domain.Ticker) bool {
	idx := fnv32(ticker.Symbol) % s.numShards
	return s.shards[idx].Push(ticker)
}

func (s *TickerSink) Shard(idx int) *ringbuffer.MPSC[domain.Ticker] {
	return s.shards[idx]
}

func (s *TickerSink) NumShards() int {
	return int(s.numShards)
}

func fnv32(s string) uint32 {
	h := uint32(2166136261)
	for i := 0; i < len(s); i++ {
		h *= 16777619
		h ^= uint32(s[i])
	}
	return h
}

type ExchangeInfo struct {
	Name         string
	ExchangeType domain.ExchangeType
}

type SubscriptionConfig struct {
	Channel        string
	BatchSize      int
	SubscribeDelay int
}
