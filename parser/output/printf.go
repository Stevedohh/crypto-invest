package output

import (
	"context"
	"fmt"
	"time"

	"crypto-arbitrage/domain"
)

type PrintfOutput struct {
	alerts <-chan domain.ArbitrageSpread
}

func NewPrintfOutput(alerts <-chan domain.ArbitrageSpread) *PrintfOutput {
	return &PrintfOutput{alerts: alerts}
}

func (p *PrintfOutput) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case s, ok := <-p.alerts:
			if !ok {
				return
			}
			fmt.Printf(
				"spread ts=%s symbol=%s spread=%.4f%% buy=%s:%s@%.8f sell=%s:%s@%.8f\n",
				time.UnixMilli(s.Timestamp).UTC().Format(time.RFC3339Nano),
				s.Symbol,
				s.SpreadPercentage,
				s.BuyExchange.Exchange, s.BuyExchange.ExchangeType, s.BuyPrice,
				s.SellExchange.Exchange, s.SellExchange.ExchangeType, s.SellPrice,
			)
		}
	}
}
