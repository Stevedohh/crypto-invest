package output

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"crypto-arbitrage/internal/domain"

	"golang.org/x/term"
)

type TableOutput struct {
	alerts  <-chan domain.ArbitrageSpread
	spreads map[string]domain.ArbitrageSpread
	mu      sync.RWMutex
	maxRows int
	ttl     time.Duration
}

func NewTableOutput(alerts <-chan domain.ArbitrageSpread, maxRows int, ttl time.Duration) *TableOutput {
	return &TableOutput{
		alerts:  alerts,
		spreads: make(map[string]domain.ArbitrageSpread),
		maxRows: maxRows,
		ttl:     ttl,
	}
}

func (t *TableOutput) Run(ctx context.Context) {
	go t.collect(ctx)
	t.render(ctx)
}

func (t *TableOutput) collect(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case spread, ok := <-t.alerts:
			if !ok {
				return
			}
			t.mu.Lock()
			key := t.spreadKey(spread)
			t.spreads[key] = spread
			t.mu.Unlock()
		}
	}
}

func (t *TableOutput) spreadKey(s domain.ArbitrageSpread) string {
	return fmt.Sprintf("%s|%s:%s|%s:%s",
		s.Symbol,
		s.BuyExchange.Exchange, s.BuyExchange.ExchangeType,
		s.SellExchange.Exchange, s.SellExchange.ExchangeType,
	)
}

func (t *TableOutput) render(ctx context.Context) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	fmt.Print("\033[?25l")
	defer fmt.Print("\033[?25h")

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			t.draw()
		}
	}
}

func (t *TableOutput) draw() {
	t.mu.Lock()
	now := time.Now().UnixMilli()
	for key, spread := range t.spreads {
		if now-spread.Timestamp > t.ttl.Milliseconds() {
			delete(t.spreads, key)
		}
	}

	sorted := make([]domain.ArbitrageSpread, 0, len(t.spreads))
	for _, s := range t.spreads {
		sorted = append(sorted, s)
	}
	t.mu.Unlock()

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].SpreadPercentage > sorted[j].SpreadPercentage
	})

	if len(sorted) > t.maxRows {
		sorted = sorted[:t.maxRows]
	}

	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		width, height = 120, 30
	}

	fmt.Print("\033[H\033[J")

	header := t.buildHeader()
	fmt.Println(header)
	fmt.Println(strings.Repeat("─", width))

	displayRows := height - 4
	if displayRows > len(sorted) {
		displayRows = len(sorted)
	}
	if displayRows > t.maxRows {
		displayRows = t.maxRows
	}

	for i := 0; i < displayRows; i++ {
		row := t.formatRow(sorted[i])
		fmt.Println(row)
	}

	fmt.Printf("\n\033[90m%s | Active: %d | Updated: %s\033[0m",
		strings.Repeat("─", 40),
		len(sorted),
		time.Now().Format("15:04:05"),
	)
}

func (t *TableOutput) buildHeader() string {
	cols := []struct {
		name  string
		width int
	}{
		{"SYMBOL", 14},
		{"SPREAD%", 10},
		{"BUY FROM", 20},
		{"BUY PRICE", 14},
		{"SELL TO", 20},
		{"SELL PRICE", 14},
		{"TIME", 12},
	}

	var parts []string
	for _, col := range cols {
		parts = append(parts, fmt.Sprintf("\033[1;36m%-*s\033[0m", col.width, col.name))
	}
	return strings.Join(parts, " │ ")
}

func (t *TableOutput) formatRow(s domain.ArbitrageSpread) string {
	ts := time.UnixMilli(s.Timestamp).Format("15:04:05")
	buyKey := fmt.Sprintf("%s:%s", s.BuyExchange.Exchange, s.BuyExchange.ExchangeType)
	sellKey := fmt.Sprintf("%s:%s", s.SellExchange.Exchange, s.SellExchange.ExchangeType)

	spreadColor := t.spreadColor(s.SpreadPercentage)

	return fmt.Sprintf("%-14s │ %s%10.4f%%\033[0m │ %-20s │ %14.8f │ %-20s │ %14.8f │ %s",
		s.Symbol,
		spreadColor,
		s.SpreadPercentage,
		buyKey,
		s.BuyPrice,
		sellKey,
		s.SellPrice,
		ts,
	)
}

func (t *TableOutput) spreadColor(spread float64) string {
	switch {
	case spread >= 1.0:
		return "\033[1;32m"
	case spread >= 0.5:
		return "\033[32m"
	case spread >= 0.3:
		return "\033[33m"
	default:
		return "\033[37m"
	}
}
