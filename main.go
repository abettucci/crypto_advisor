package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
	"wmkahnlein/financial_advisor/internal/llmClient"
	"wmkahnlein/financial_advisor/internal/loader"
	"wmkahnlein/financial_advisor/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	ACTION_BUY  = "buy"
	ACTION_SELL = "sell"
	ACTION_HOLD = "hold"
)

func main() {
	tradingPair := "BTCUSDT"
	analysisWindow := 1
	timeUnitStr := "h"
	windowPeriod := fmt.Sprintf("%d%s", analysisWindow, timeUnitStr)
	candleData := make([]string, 0)
	candlePeriod := "5m"
	llmMessages := make([]*models.LLMConversation, 0)
	httpClient := &http.Client{}
	dbpool, err := pgxpool.New(context.Background(), os.Getenv("DB_URL"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to create connection pool: %v\n", err)
		return
	}
	defer dbpool.Close()
	currentTime := time.Now()
	startTime := currentTime.Add(-time.Duration(analysisWindow) * time.Hour)

	llmService := llmClient.Client{
		LLMUrl:     "http://localhost:8081",
		HTTPClient: httpClient,
	}

	dataService := loader.Loader{
		BinanceUrl:          "https://api.binance.com",
		BinanceApiKey:       os.Getenv("BINANCE_API_KEY"),
		BinanceSecretApiKey: os.Getenv("BINANCE_API_SECRET_KEY"),
		CoinMktURL:          "https://pro-api.coinmarketcap.com",
		CoinMktApiKey:       os.Getenv("COIN_MKT_CAP"),
		HTTPClient:          httpClient,
		PgxPool:             dbpool,
	}

	// Initialize demo wallet balances for simulation
	dataService.PutLocalBalance(&models.WalletBalance{
		Activate:   true,
		Balance:    "50.00000000",
		WalletName: "Spot",
		Coin:       "USDT",
	})

	dataService.PutLocalBalance(&models.WalletBalance{
		Activate:   true,
		Balance:    "0.00000000",
		WalletName: "Spot",
		Coin:       "BTC",
	})

	// Fetch current market price data
	avgPrice, err := dataService.GetAvgPrice(tradingPair)
	if err != nil {
		fmt.Println("Error getting avg price")
		fmt.Println(err)
		return
	}

	// Retrieve and store trading history
	orderHistory, err := dataService.GetOrders(
		&models.OrderRequest{
			Symbol:    tradingPair,
			Timestamp: currentTime.UnixMilli(),
		},
	)

	if err != nil {
		fmt.Println("Get orders error")
		fmt.Println(err)
		return
	}

	for _, order := range orderHistory {
		_, err := dataService.PutLocalTrade(order)
		if err != nil {
			fmt.Printf("Error inserting order: %v", err)
			os.Exit(1)
		}
	}

	orderHistoryJSON, err := json.Marshal(&orderHistory)
	if err != nil {
		fmt.Println("Error marshaling orders")
		fmt.Println(err)
		return
	}

	// Get price change statistics
	priceStats, err := dataService.GetPriceChangeStats(&models.TickerRequest{
		Symbol:     tradingPair,
		WindowSize: windowPeriod,
	})

	if err != nil {
		fmt.Println("Get price change stats error")
		fmt.Println(err)
		return
	}

	priceStatsJSON, err := json.Marshal(&priceStats)
	if err != nil {
		fmt.Println("Error marshaling price stats")
		fmt.Println(err)
		return
	}

	// Fetch candlestick data for technical analysis
	candleRequest := models.CandleStickRequest{
		Symbol:    tradingPair,
		Interval:  candlePeriod,
		StartTime: startTime.UnixMilli(),
		EndTime:   currentTime.UnixMilli(),
	}

	ohlcvData, err := dataService.GetCandleSticks(&candleRequest)

	if err != nil {
		fmt.Println("Get candlesticks error")
		fmt.Println(err)
		return
	}

	for _, candle := range ohlcvData {
		candleJSON, err := json.Marshal(&candle)
		if err != nil {
			fmt.Println("Error marshaling candlestick")
			return
		}
		candleData = append(candleData, string(candleJSON))
	}

	// Get market sentiment indicator
	marketSentiment, err := dataService.GetSentiment()
	if err != nil {
		fmt.Println("Error getting sentiment data")
		fmt.Println(err)
		return
	}

	// Build LLM conversation context with market data
	llmMessages = append(llmMessages, &models.LLMConversation{
		Role:    "system",
		Content: fmt.Sprintf("You are an experienced cryptocurrency trader. Analyze market data for Bitcoin/USDT over the past %s. Determine the optimal action: buy, sell, or hold to maximize profitability.", windowPeriod),
	})

	llmMessages = append(llmMessages, &models.LLMConversation{
		Role:    "user",
		Content: fmt.Sprintf("Average price over the last %d minutes: %s", avgPrice.Mins, avgPrice.Price),
	})

	llmMessages = append(llmMessages, &models.LLMConversation{
		Role:    "user",
		Content: fmt.Sprintf("Price movement statistics for %s: %s", windowPeriod, string(priceStatsJSON)),
	})

	llmMessages = append(llmMessages, &models.LLMConversation{
		Role:    "user",
		Content: fmt.Sprintf("OHLCV candlestick data (%s intervals) for %s: %s", candlePeriod, windowPeriod, candleData),
	})

	llmMessages = append(llmMessages, &models.LLMConversation{
		Role:    "user",
		Content: "Current portfolio: 50 USDT and 0 BTC",
	})

	if len(orderHistory) > 0 {
		llmMessages = append(llmMessages, &models.LLMConversation{
			Role:    "user",
			Content: fmt.Sprintf("Previous trading orders: %s", string(orderHistoryJSON)),
		})
	}

	llmMessages = append(llmMessages, &models.LLMConversation{
		Role:    "user",
		Content: fmt.Sprintf("Market sentiment index: %d (%s)", marketSentiment.Data.Value, marketSentiment.Data.ValueClassification),
	})

	llmMessages = append(llmMessages, &models.LLMConversation{
		Role:    "user",
		Content: "Based on the provided market analysis, determine your trading decision. Respond in JSON format: {\"action\": \"buy\"|\"sell\"|\"hold\", \"amount\": numeric value for buy/sell, empty string for hold}",
	})

	llmResponse, err := llmService.Ask(
		&models.LLMQuestionMeta{
			Model:    "DeepSeek-R1-Distill-Qwen",
			Messages: llmMessages,
		},
	)

	if err != nil {
		fmt.Println("Error querying LLM")
		fmt.Println(err)
		return
	}

	var llmResult models.DeepSeekResponse{}
	err = json.Unmarshal(llmResponse, &llmResult)

	if err != nil {
		fmt.Println("Error parsing LLM response")
		fmt.Println(err)
		return
	}

	responseParts := strings.Split(llmResult.Choices[0].Message.Content, "</think>")

	if len(responseParts) > 0 {
		fmt.Println("Trading Recommendation:")
		fmt.Println(responseParts[0])
	}

	if len(responseParts) > 1 {
		fmt.Println("\nReasoning:")
		fmt.Println(responseParts[1])
	}
}
