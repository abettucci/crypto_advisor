package models

type AvgPrice struct {
	Mins      int    `json:"mins"`
	Price     string `json:"price"`
	CloseTime int    `json:"closeTime"`
}

type TickerRequest struct {
	Symbol     string `json:"symbol"`
	WindowSize string `json:"windowSize"`
	Type       string `json:"type"`
}

type Ticker struct {
	PriceChange        string `json:"priceChange"`
	PriceChangePercent string `json:"priceChangePercent"`
	WeightedAvgPrice   string `json:"weightedAvgPrice"`
	OpenPrice          string `json:"openPrice"`
	HighPrice          string `json:"highPrice"`
	LowPrice           string `json:"lowPrice"`
	Volume             string `json:"volume"`
	// OpenTime           int    `json:"openTime"`
	// CloseTime          int    `json:"closeTime"`
}

type CandleStickRequest struct {
	Symbol    string `json:"symbol"`
	Interval  string `json:"interval"`
	Limit     int    `json:"limit"`
	StartTime int64  `json:"startTime"`
	EndTime   int64  `json:"endTime"`
}

type CandleStick struct {
	OpenTime                 string `json:"openTime"`
	OpenPrice                string `json:"openPrice"`
	HighPrice                string `json:"highPrice"`
	LowPrice                 string `json:"lowPrice"`
	ClosePrice               string `json:"closePrice"`
	Volume                   string `json:"volume"`
	CloseTime                string `json:"closeTime"`
	QuoteAssetVolume         string `json:"quoteAssetVolume"`
	NumberOfTrades           int    `json:"numberOfTrades"`
	TakerBuyBaseAssetVolume  string `json:"takerBuyBaseAssetVolume"`
	TakerBuyQuoteAssetVolume string `json:"takerBuyQuoteAssetVolume"`
}

type LLMQuestionMeta struct {
	Model    string             `json:"model"`
	Messages []*LLMConversation `json:"messages"`
}

type LLMConversation struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type LLMQuestion struct {
	Context string `json:"context"`
	Prompt  string `json:"prompt"`
}

type OrderRequest struct {
	Symbol    string `json:"symbol"`
	Limit     int    `json:"limit"`
	StartTime int64  `json:"startTime"`
	EndTime   int64  `json:"endTime"`
	Timestamp int64  `json:"timestamp"`
}

type Order struct {
	OrderId     int    `json:"orderId"`
	Price       string `json:"price"`
	ExecutedQty string `json:"executedQty"`
	Status      string `json:"status"`
	Type        string `json:"type"`
	Side        string `json:"side"`
	StopPrice   string `json:"stopPrice"`
	Time        int64  `json:"time"`
	UpdateTime  int64  `json:"updateTime"`
	IsWorking   bool   `json:"isWorking"`
}

type WalletBalanceRequest struct {
	QuoteAsset string `json:"quoteAsset"`
	RecvWindow int    `json:"recvWindow"`
	Timestamp  int64  `json:"timestamp"`
}

type WalletBalance struct {
	Activate   bool   `json:"activate"`
	Balance    string `json:"balance"`
	WalletName string `json:"walletName"`
	Coin       string `json:"coin"`
}
