# Eulerpool SDK for Go

Official Go SDK for the [Eulerpool Financial Data API](https://eulerpool.com/developers).

## Installation

```bash
go get github.com/eulerpool/eulerpool-go
```

## Quick Start

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	eulerpool "github.com/eulerpool/eulerpool-go"
)

func main() {
	client := eulerpool.NewClient("YOUR_API_KEY")
	ctx := context.Background()

	// Get a company profile
	profile, err := client.Equity.Profile(ctx, "US0378331005")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(profile))

	// Get income statement
	income, err := client.Equity.IncomeStatement(ctx, "US0378331005")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(income))

	// Get ETF holdings
	holdings, err := client.Etf.Holdings(ctx, "IE00B4L5Y983")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(holdings))

	// Parse into a struct
	var result map[string]interface{}
	json.Unmarshal(profile, &result)
	fmt.Printf("Company: %s\n", result["name"])
}
```

## Authentication

Pass your API key when creating the client. By default, it is sent as a `?token=` query parameter. To use the `Authorization: Bearer` header instead:

```go
client := eulerpool.NewClient("YOUR_API_KEY", &eulerpool.ClientOptions{
	UseAuthHeader: true,
})
```

Get your free API key at [eulerpool.com/developers/register](https://eulerpool.com/developers/register).

## Configuration

```go
client := eulerpool.NewClient("YOUR_API_KEY", &eulerpool.ClientOptions{
	BaseURL:       "https://api.eulerpool.com/api/1", // default
	UseAuthHeader: false,                              // default: use ?token= query param
	MaxRetries:    2,                                  // default
	Timeout:       30 * time.Second,                   // default
})
```

## Available Services

| Service | Accessor | Methods |
|---------|----------|---------|
| Equity | `client.Equity` | Profile, Quotes, BalanceSheet, IncomeStatement, CashFlowStatement, Ownership, Executives, Peers, SupplyChain, Segments, Estimates, Splits, Dividends, DividendsByFy, InsiderTrades, EsgRating, ShortVolume, ShortInterestPositions, Regions, CountryInsiderTrades, Swot, Discover, Metrics, Upgrades, Overview, IncomeStatementQuarterly, CashFlowStatementQuarterly, FundamentalsQuarterly, Aaqs, SharesOutstanding, MarketCap, Candles, InsiderTradesDerivatives, InsiderTradesEu, ValuationHistory, Returns, Growth, Margins, DividendQuality, Kpi, Coverage, List, Search |
| Equity Extended | `client.EquityExtended` | Aaqs, OptionsChain, TechnicalSignals, BasicFinancials, EbitdaEstimates, SecFilings, EarningsCalendar, TechIndicators, PriceTargetHistory, Peers, ShortInterest, ShortVolume, IndexHistory, MarketNews, SymbolChanges, IsinChanges, FinancialsReported, AggregateSignals |
| ETF | `client.Etf` | Profile, Holdings, Sectors, Countries, Quotes, Description, List |
| Macro | `client.Macro` | Countries, Country, Indicator, FredSeries, FredObservations, EcbSeries, EcbObservations, ImfSeries, ImfObservations, WorldbankSeries, WorldbankObservations, EurostatSeries, EurostatObservations, Search, LatestFred, LatestEcb, CalendarProperties, Calendar, CountryRisk |
| Forex | `client.Forex` | List, Rates |
| Bonds | `client.Bonds` | Profile, Prices, YieldCurve, List, Ticks |
| Crypto | `client.Crypto` | List, Profile, Quotes |
| Crypto Extended | `client.CryptoExtended` | TopCoins, MarketOverview, Analysis, Derivatives, Onchain, Defi, DefiProtocols, DefiYields, DexVolumes, Stablecoins, FearGreedHistory, Candles, ChainTvl, DefiFees, StablecoinSupply, BridgeVolumes, FundingRates, OpenInterest, Intraday, SymbolMap |
| Market | `client.Market` | QuotesLatest, QuotesIntraday, Options, Analytics52Week, Indicators, Fx, QuotesExchanges, AnalyticsFxReturns, TopMovers, MarketStatus, QuotesBulk, AnalyticsRisk, AnalyticsCorrelation, Holidays |
| Alternative | `client.Alternative` | SuperinvestorsList, SuperinvestorsHoldings, SuperinvestorsTopHoldings, SuperinvestorsRecentActivity, CongressTrading, InvestmentThemes, FearAndGreed, Cot, GoogleTrends, WikipediaPageviews |
| Sentiment | `client.Sentiment` | InsiderSentiment, NewsSentiment, SocialSentiment, PriceMetrics, FundOwnership, InstitutionalOwnership, SectorMetrics |
| Research | `client.Research` | Recommendations, News, PressReleases |
| Calendar | `client.Calendar` | Ipo, Dividends, Earnings, EarningsBySymbol, EarningsSurprises |
| Screener | `client.Screener` | Screen, Universe, Search, Metadata |
| Mutual Fund | `client.MutualFund` | Profile, Holdings, Sectors, Countries |
| Commodity | `client.Commodity` | Profile, Quotes, List |
| Institutional | `client.Institutional` | Profile, Portfolio |
| Certificates | `client.Certificates` | Profile, List, Quotes |
| Earning Calls | `client.EarningCalls` | List, Transcript |
| Index | `client.Index` | Constituents |
| Fair Value | `client.FairValue` | ByIsin |
| AAQ | `client.Aaq` | ByIsin |
| News | `client.News` | Feed, List, ByName, ByIsin |
| Trends | `client.Trends` | TickerTrends |
| ICE-SWAP | `client.IceSwap` | Data |

## Error Handling

```go
import "errors"

profile, err := client.Equity.Profile(ctx, "US0378331005")
if err != nil {
	var authErr *eulerpool.AuthenticationError
	var rateErr *eulerpool.RateLimitError

	if errors.As(err, &authErr) {
		fmt.Println("Invalid API key")
	} else if errors.As(err, &rateErr) {
		fmt.Printf("Rate limited. Retry after %ds\n", rateErr.RetryAfter)
	} else {
		fmt.Println("API error:", err)
	}
}
```

## Requirements

- Go >= 1.21
- Zero external dependencies (stdlib only)

## License

MIT
