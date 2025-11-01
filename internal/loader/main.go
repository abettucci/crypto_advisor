package loader

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"
	"wmkahnlein/financial_advisor/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type WalletName string

const (
	SPOT WalletName = "Spot"
)

type Loader struct {
	BinanceUrl          string
	BinanceApiKey       string
	BinanceSecretApiKey string
	CoinMktURL          string
	CoinMktApiKey       string
	HTTPClient          *http.Client
	PgxPool             *pgxpool.Pool
}

func (l *Loader) doRequest(req *http.Request) ([]byte, error) {
	req.Header.Set("Content-Type", "application/json")

	response, err := l.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer response.Body.Close()

	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP error %d: %s (URL: %s)", response.StatusCode, responseBody, req.URL)
	}

	return responseBody, nil
}

func (loader *Loader) GetAvgPrice(symbol string) (*models.AvgPrice, error) {
	apiUrl := fmt.Sprintf("%s/api/v3/avgPrice?symbol=%s", loader.BinanceUrl, symbol)
	resp, err := http.Get(apiUrl)

	if err != nil {
		return &models.AvgPrice{}, err
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &models.AvgPrice{}, err
	}

	var priceData models.AvgPrice
	if err := json.Unmarshal(body, &priceData); err != nil {
		return &models.AvgPrice{}, err
	}

	fmt.Printf("Average price for %s: %s\n", symbol, priceData.Price)

	return &priceData, nil
}

func (loader *Loader) GetPriceChangeStats(request *models.TickerRequest) (*models.Ticker, error) {
	endpoint := fmt.Sprintf("%s/api/v3/ticker?symbol=%s&windowSize=%s", loader.BinanceUrl, request.Symbol, request.WindowSize)
	resp, err := http.Get(endpoint)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var tickerData models.Ticker
	if err := json.Unmarshal(responseBody, &tickerData); err != nil {
		return nil, err
	}

	return &tickerData, nil
}

func (loader *Loader) GetCandleSticks(request *models.CandleStickRequest) ([]*models.CandleStick, error) {
	var rawCandleData [][]any
	var processedCandles []*models.CandleStick

	klinesUrl := fmt.Sprintf("%s/api/v3/klines?symbol=%s&interval=%s&startTime=%d&endTime=%d",
		loader.BinanceUrl, request.Symbol, request.Interval, request.StartTime, request.EndTime)
	resp, err := http.Get(klinesUrl)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(responseBody, &rawCandleData); err != nil {
		fmt.Println("Error parsing candlestick JSON:", err)
		return nil, err
	}

	for _, candle := range rawCandleData {
		openTime := time.UnixMilli(int64(candle[0].(float64))).String()
		openPrice := candle[1].(string)
		highPrice := candle[2].(string)
		lowPrice := candle[3].(string)
		closePrice := candle[4].(string)
		volume := candle[5].(string)
		closeTime := time.UnixMilli(int64(candle[6].(float64))).String()
		quoteAssetVolume := candle[7].(string)
		numberOfTrades := int(candle[8].(float64))
		takerBuyBaseAssetVolume := candle[9].(string)
		takerBuyQuoteAssetVolume := candle[10].(string)
		processedCandles = append(processedCandles, &models.CandleStick{
			OpenTime:                 openTime,
			OpenPrice:                openPrice,
			HighPrice:                highPrice,
			LowPrice:                 lowPrice,
			ClosePrice:               closePrice,
			Volume:                   volume,
			CloseTime:                closeTime,
			QuoteAssetVolume:         quoteAssetVolume,
			NumberOfTrades:           numberOfTrades,
			TakerBuyBaseAssetVolume:  takerBuyBaseAssetVolume,
			TakerBuyQuoteAssetVolume: takerBuyQuoteAssetVolume,
		})
	}

	return processedCandles, nil
}

func (loader *Loader) GetSentiment() (*models.Sentiment, error) {
	sentimentEndpoint := fmt.Sprintf("%s/v3/fear-and-greed/latest", loader.CoinMktURL)
	req, err := http.NewRequest("GET", sentimentEndpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-CMC_PRO_API_KEY", loader.CoinMktApiKey)

	responseBody, err := loader.doRequest(req)
	if err != nil {
		return nil, err
	}

	var sentimentData models.Sentiment
	if err := json.Unmarshal(responseBody, &sentimentData); err != nil {
		fmt.Println("Error parsing sentiment data:", err)
		return nil, err
	}

	return &sentimentData, nil
}

func (loader *Loader) GetOrders(request *models.OrderRequest) ([]*models.Order, error) {
	var listOrders []*models.Order
	var filteredOrders []*models.Order
	var queryString = url.Values{}
	queryString.Add("symbol", request.Symbol)
	queryString.Add("timestamp", strconv.Itoa(int(request.Timestamp)))
	queryString.Add("recvWindow", "60000")

	encodedQueryString := queryString.Encode()
	mac := hmac.New(sha256.New, []byte(loader.BinanceSecretApiKey))
	_, err := mac.Write([]byte(encodedQueryString))
	if err != nil {
		return nil, err
	}
	queryString.Add("signature", fmt.Sprintf("%x", (mac.Sum(nil))))
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v3/allOrders?%s", loader.BinanceUrl, queryString.Encode()), nil)
	req.Header.Set("X-MBX-APIKEY", loader.BinanceApiKey)

	if err != nil {
		return nil, err
	}

	body, err := loader.doRequest(req)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(body, &listOrders); err != nil {
		fmt.Println("Error parsing JSON:", err)
		return nil, err
	}

	for _, order := range listOrders {
		if order.Price != "0.00000000" {
			filteredOrders = append(filteredOrders, order)
		}
	}

	return filteredOrders, err
}

func (loader *Loader) GetLocalTrades() ([]*models.Order, error) {
	var orders []*models.Order
	rows, err := loader.PgxPool.Query(context.Background(), "SELECT * from Orders;")
	if err != nil {
		fmt.Fprintf(os.Stderr, "QueryRow failed: %v\n", err)
		os.Exit(1)
	}
	defer rows.Close()
	for rows.Next() {
		var order models.Order
		if err := rows.Scan(
			&order.OrderId,
			&order.Price,
			&order.ExecutedQty,
			&order.Status,
			&order.Type,
			&order.Side,
			&order.StopPrice,
			&order.Time,
			&order.UpdateTime,
			&order.IsWorking,
		); err != nil {
			return nil, fmt.Errorf("error: %v", err)
		}
		orders = append(orders, &order)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error: %v", err)
	}
	return orders, nil
}

func (loader *Loader) PutLocalTrade(order *models.Order) (int64, error) {
	res, err := loader.PgxPool.Exec(context.Background(), `
		INSERT INTO Orders (orderId, price, executedQty, status, type, side, stopPrice, time, updateTime, isWorking) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) ON CONFLICT (orderId) DO NOTHING`,
		order.OrderId, order.Price, order.ExecutedQty, order.Status, order.Type, order.Side, order.StopPrice, order.Time, order.UpdateTime, order.IsWorking,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Put trade failed: %v\n", err)
		return 0, fmt.Errorf("put trade error: %v", err)
	}
	id := res.RowsAffected()
	return id, nil
}

func (loader *Loader) GetWalletBalance(request *models.WalletBalanceRequest, walletName WalletName) (res []*models.WalletBalance, e error) {
	var queryString = url.Values{}
	queryString.Add("quoteAsset", request.QuoteAsset)
	queryString.Add("timestamp", strconv.Itoa(int(request.Timestamp)))
	queryString.Add("recvWindow", "60000")

	encodedQueryString := queryString.Encode()
	mac := hmac.New(sha256.New, []byte(loader.BinanceSecretApiKey))
	_, err := mac.Write([]byte(encodedQueryString))
	if err != nil {
		return nil, err
	}
	queryString.Add("signature", fmt.Sprintf("%x", (mac.Sum(nil))))
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/sapi/v1/asset/wallet/balance?%s", loader.BinanceUrl, queryString.Encode()), nil)
	req.Header.Set("X-MBX-APIKEY", loader.BinanceApiKey)

	if err != nil {
		return nil, err
	}

	body, err := loader.doRequest(req)
	if err != nil {
		return nil, err
	}

	var walletBalance []*models.WalletBalance
	err = json.Unmarshal(body, &walletBalance)

	for _, balance := range walletBalance {
		if WalletName(balance.WalletName) == walletName {
			res = append(res, balance)
		}
	}
	return res, err
}

func (loader *Loader) PutLocalBalance(balance *models.WalletBalance) (int64, error) {
	res, err := loader.PgxPool.Exec(context.Background(), `
		INSERT INTO Balances (coin_id, wallet_id, activate, balance, time) 
		VALUES (
			(SELECT coin_id FROM Coins WHERE name = $1),
			(SELECT wallet_id FROM Wallets WHERE name = $2), 
			$3, 
			$4, 
			$5) ON CONFLICT (coin_id, wallet_id) DO NOTHING`,
		balance.Coin, balance.WalletName, balance.Activate, balance.Balance, time.Now().UnixMilli(),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Put balance failed: %v\n", err)
		return 0, fmt.Errorf("put balance error: %v", err)
	}
	id := res.RowsAffected()
	return id, nil
}
