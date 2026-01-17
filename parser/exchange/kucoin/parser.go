package kucoin

import (
	"strings"

	jsoniter "github.com/json-iterator/go"
)

func NormalizeSpotSymbol(raw string) string {
	return strings.ReplaceAll(raw, "-", "")
}

func DenormalizeSpotSymbol(normalized string) string {
	if len(normalized) < 4 {
		return normalized
	}
	if strings.HasSuffix(normalized, "USDT") {
		base := strings.TrimSuffix(normalized, "USDT")
		return base + "-USDT"
	}
	return normalized
}

func NormalizeFuturesSymbol(raw string) string {
	s := strings.TrimSuffix(raw, "M")
	s = strings.ReplaceAll(s, "XBT", "BTC")
	return s
}

func DenormalizeFuturesSymbol(normalized string) string {
	s := strings.ReplaceAll(normalized, "BTC", "XBT")
	return s + "M"
}

func ExtractChannelForType(tickerType string) func([]byte) string {
	return func(data []byte) string {
		t := jsoniter.Get(data, "T").ToString()
		if t == tickerType {
			return tickerType
		}
		return ""
	}
}
