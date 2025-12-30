package gate

import (
	"strings"

	jsoniter "github.com/json-iterator/go"
)

func NormalizeSymbol(raw string) string {
	return strings.ReplaceAll(raw, "_", "")
}

func DenormalizeSymbol(normalized string) string {
	if len(normalized) < 4 {
		return normalized
	}
	if strings.HasSuffix(normalized, "USDT") {
		base := strings.TrimSuffix(normalized, "USDT")
		return base + "_USDT"
	}
	return normalized
}

func ExtractChannel(data []byte) string {
	channel := jsoniter.Get(data, "channel").ToString()
	if channel == "" {
		return ""
	}

	event := jsoniter.Get(data, "event").ToString()
	if event != "update" {
		return ""
	}

	return channel
}
