package config

import (
	"os"
	"runtime"
	"time"

	"gopkg.in/yaml.v3"
)

type ExchangeConfig struct {
	SpotEnabled    bool `yaml:"spot_enabled"`
	FuturesEnabled bool `yaml:"futures_enabled"`
}

type Config struct {
	NumWorkers         int            `yaml:"num_workers"`
	MainChannelBuffer  int            `yaml:"main_channel_buffer"`
	WorkerChanBuffer   int            `yaml:"worker_chan_buffer"`
	AlertChanBuffer    int            `yaml:"alert_chan_buffer"`
	MinSpreadPercent   float64        `yaml:"min_spread_percent"`
	MaxSpreadPercent   float64        `yaml:"max_spread_percent"`
	SymbolPollInterval time.Duration  `yaml:"symbol_poll_interval"`
	MinVolume24h       float64        `yaml:"min_volume_24h"`
	TableMaxRows       int            `yaml:"table_max_rows"`
	TableTTL           time.Duration  `yaml:"table_ttl"`
	Gate               ExchangeConfig `yaml:"gate"`
	Kucoin             ExchangeConfig `yaml:"kucoin"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		NumWorkers:         runtime.NumCPU() * 2,
		MainChannelBuffer:  100000,
		WorkerChanBuffer:   10000,
		AlertChanBuffer:    1000,
		MinSpreadPercent:   0.1,
		MaxSpreadPercent:   1.5,
		SymbolPollInterval: 10 * time.Minute,
		MinVolume24h:       200000,
		TableMaxRows:       50,
		TableTTL:           30 * time.Second,
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
