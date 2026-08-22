package eulerpool

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

type CryptoExtendedService struct{ c *httpClient }

func (s *CryptoExtendedService) TopCoins(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/crypto-extended/top-coins", nil)
}

func (s *CryptoExtendedService) MarketOverview(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/crypto-extended/market-overview", nil)
}

func (s *CryptoExtendedService) Analysis(ctx context.Context, symbol string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/crypto-extended/analysis/%s", url.PathEscape(symbol)), nil)
}

func (s *CryptoExtendedService) Derivatives(ctx context.Context, symbol string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/crypto-extended/derivatives/%s", url.PathEscape(symbol)), nil)
}

func (s *CryptoExtendedService) Onchain(ctx context.Context, symbol string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/crypto-extended/onchain/%s", url.PathEscape(symbol)), nil)
}

func (s *CryptoExtendedService) Defi(ctx context.Context, symbol string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/crypto-extended/defi/%s", url.PathEscape(symbol)), nil)
}

func (s *CryptoExtendedService) DefiProtocols(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/crypto-extended/defi-protocols", nil)
}

func (s *CryptoExtendedService) DefiYields(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/crypto-extended/defi-yields", nil)
}

func (s *CryptoExtendedService) DexVolumes(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/crypto-extended/dex-volumes", nil)
}

func (s *CryptoExtendedService) Stablecoins(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/crypto-extended/stablecoins", nil)
}

func (s *CryptoExtendedService) FearGreedHistory(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/crypto-extended/fear-greed-history", nil)
}

func (s *CryptoExtendedService) Candles(ctx context.Context, symbol string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/crypto-extended/candles/%s", url.PathEscape(symbol)), nil)
}

func (s *CryptoExtendedService) ChainTvl(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/crypto-extended/chain-tvl", nil)
}

func (s *CryptoExtendedService) DefiFees(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/crypto-extended/defi-fees", nil)
}

func (s *CryptoExtendedService) StablecoinSupply(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/crypto-extended/stablecoin-supply", nil)
}

func (s *CryptoExtendedService) BridgeVolumes(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/crypto-extended/bridge-volumes", nil)
}

func (s *CryptoExtendedService) FundingRates(ctx context.Context, symbol string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/crypto-extended/funding-rates/%s", url.PathEscape(symbol)), nil)
}

func (s *CryptoExtendedService) OpenInterest(ctx context.Context, symbol string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/crypto-extended/open-interest/%s", url.PathEscape(symbol)), nil)
}

func (s *CryptoExtendedService) Intraday(ctx context.Context, symbol string) (json.RawMessage, error) {
	return s.c.get(ctx, fmt.Sprintf("/crypto-extended/intraday/%s", url.PathEscape(symbol)), nil)
}

func (s *CryptoExtendedService) SymbolMap(ctx context.Context) (json.RawMessage, error) {
	return s.c.get(ctx, "/crypto-extended/symbol-map", nil)
}
