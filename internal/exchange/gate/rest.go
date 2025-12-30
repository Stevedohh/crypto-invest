package gate

import (
	"context"
	"net/http"

	"crypto-arbitrage/internal/domain"

	jsoniter "github.com/json-iterator/go"
)

type RestAdapter struct {
	exchangeType domain.ExchangeType
	apiURL       string
}

func NewRestSpotAdapter() *RestAdapter {
	return &RestAdapter{
		exchangeType: domain.Spot,
		apiURL:       SpotAPIURL,
	}
}

func NewRestFuturesAdapter() *RestAdapter {
	return &RestAdapter{
		exchangeType: domain.Futures,
		apiURL:       FuturesAPIURL,
	}
}

func (a *RestAdapter) Exchange() string {
	return ExchangeName
}

func (a *RestAdapter) Type() domain.ExchangeType {
	return a.exchangeType
}

func (a *RestAdapter) FetchSymbols(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.apiURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if a.exchangeType == domain.Spot {
		return a.parseSpotSymbols(resp)
	}
	return a.parseFuturesSymbols(resp)
}

func (a *RestAdapter) parseSpotSymbols(resp *http.Response) ([]string, error) {
	var pairs []SpotCurrencyPair
	if err := jsoniter.NewDecoder(resp.Body).Decode(&pairs); err != nil {
		return nil, err
	}

	symbols := make([]string, 0, len(pairs))
	for _, p := range pairs {
		if p.TradeStatus == "tradable" {
			symbols = append(symbols, NormalizeSymbol(p.ID))
		}
	}

	return symbols, nil
}

func (a *RestAdapter) parseFuturesSymbols(resp *http.Response) ([]string, error) {
	var contracts []FuturesContract
	if err := jsoniter.NewDecoder(resp.Body).Decode(&contracts); err != nil {
		return nil, err
	}

	symbols := make([]string, 0, len(contracts))
	for _, c := range contracts {
		if !c.InDelisting {
			symbols = append(symbols, NormalizeSymbol(c.Name))
		}
	}

	return symbols, nil
}
