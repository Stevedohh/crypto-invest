package kucoin

import (
	"context"
	"net/http"
	"strconv"

	"crypto-arbitrage/internal/domain"

	jsoniter "github.com/json-iterator/go"
)

type SpotRestAdapter struct {
	minVolume float64
}

func NewSpotRestAdapter(minVolume float64) *SpotRestAdapter {
	return &SpotRestAdapter{
		minVolume: minVolume,
	}
}

func (a *SpotRestAdapter) Exchange() string {
	return ExchangeName
}

func (a *SpotRestAdapter) Type() domain.ExchangeType {
	return domain.Spot
}

func (a *SpotRestAdapter) FetchSymbols(ctx context.Context) ([]string, error) {
	tradable, err := a.fetchTradableSymbols(ctx)
	if err != nil {
		return nil, err
	}

	volumeMap, err := a.fetchVolumeMap(ctx)
	if err != nil {
		return nil, err
	}

	symbols := make([]string, 0, len(tradable))
	for _, sym := range tradable {
		if vol, ok := volumeMap[sym]; ok && vol >= a.minVolume {
			symbols = append(symbols, NormalizeSpotSymbol(sym))
		}
	}

	return symbols, nil
}

func (a *SpotRestAdapter) fetchTradableSymbols(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, SpotAPIURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	var response SpotSymbolsResponse
	if err := jsoniter.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	symbols := make([]string, 0, len(response.Data))
	for _, s := range response.Data {
		if s.EnableTrading {
			symbols = append(symbols, s.Symbol)
		}
	}

	return symbols, nil
}

func (a *SpotRestAdapter) fetchVolumeMap(ctx context.Context) (map[string]float64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, SpotTickersAPIURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	var response SpotTickersResponse
	if err := jsoniter.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	volumeMap := make(map[string]float64, len(response.Data.Ticker))
	for _, t := range response.Data.Ticker {
		vol, _ := strconv.ParseFloat(t.VolValue, 64)
		volumeMap[t.Symbol] = vol
	}

	return volumeMap, nil
}
