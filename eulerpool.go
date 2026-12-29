package eulerpool

import "time"

// ClientOptions configures the Eulerpool API client.
type ClientOptions struct {
	BaseURL       string
	UseAuthHeader bool
	MaxRetries    int
	Timeout       time.Duration
}

// Client is the Eulerpool API client.
type Client struct {
	Equity         *EquityService
	EquityExtended *EquityExtendedService
	Etf            *EtfService
	Macro          *MacroService
	Forex          *ForexService
	Bonds          *BondsService
	Crypto         *CryptoService
	CryptoExtended *CryptoExtendedService
	Market         *MarketService
	Alternative    *AlternativeService
	Sentiment      *SentimentService
	Research       *ResearchService
	Calendar       *CalendarService
	Screener       *ScreenerService
	MutualFund     *MutualFundService
	Commodity      *CommodityService
	Institutional  *InstitutionalService
	Certificates   *CertificatesService
	EarningCalls   *EarningCallsService
	Identifiers    *IdentifiersService
	Index          *IndexService
	News           *NewsService
	Trends         *TrendsService
	IceSwap        *IceSwapService
	FairValue      *FairValueService
	Aaq            *AaqService
	Stream         *StreamService
}

// NewClient creates a new Eulerpool API client.
func NewClient(apiKey string, opts ...*ClientOptions) *Client {
	var o *ClientOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	h := newHTTPClient(apiKey, o)
	return &Client{
		Equity:         &EquityService{h},
		EquityExtended: &EquityExtendedService{h},
		Etf:            &EtfService{h},
		Macro:          &MacroService{h},
		Forex:          &ForexService{h},
		Bonds:          &BondsService{h},
		Crypto:         &CryptoService{h},
		CryptoExtended: &CryptoExtendedService{h},
		Market:         &MarketService{h},
		Alternative:    &AlternativeService{h},
		Sentiment:      &SentimentService{h},
		Research:       &ResearchService{h},
		Calendar:       &CalendarService{h},
		Screener:       &ScreenerService{h},
		MutualFund:     &MutualFundService{h},
		Commodity:      &CommodityService{h},
		Institutional:  &InstitutionalService{h},
		Certificates:   &CertificatesService{h},
		EarningCalls:   &EarningCallsService{h},
		Identifiers:    &IdentifiersService{h},
		Index:          &IndexService{h},
		News:           &NewsService{h},
		Trends:         &TrendsService{h},
		IceSwap:        &IceSwapService{h},
		FairValue:      &FairValueService{h},
		Aaq:            &AaqService{h},
		Stream:         &StreamService{h},
	}
}
