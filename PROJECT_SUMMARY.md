# AI-Powered Cryptocurrency Trading Advisor

## Overview
An intelligent trading bot that leverages Large Language Models (LLMs) to provide automated cryptocurrency investment recommendations. The system combines real-time market data analysis, sentiment indicators, and advanced AI reasoning to generate buy, sell, or hold decisions for Bitcoin/USDT trading pairs.

## Key Features

### 🤖 **AI-Driven Decision Making**
- Utilizes DeepSeek-R1-Distill-Qwen model for sophisticated market analysis
- Processes multiple data sources simultaneously to generate trading recommendations
- Provides reasoning behind each trading decision with structured JSON responses

### 📊 **Multi-Source Data Integration**
- **Binance API**: Real-time price data, candlestick charts, and order history
- **CoinMarketCap API**: Fear & Greed Index for market sentiment analysis
- **PostgreSQL Database**: Historical trade tracking and portfolio balance management

### 📈 **Comprehensive Market Analysis**
- **Technical Analysis**: OHLCV candlestick data with configurable time intervals
- **Price Statistics**: Rolling window price change metrics and weighted averages
- **Market Sentiment**: Real-time fear & greed indicators
- **Historical Context**: Previous trading orders and portfolio performance

### 🔧 **Technical Architecture**
- **Language**: Go (Golang) with structured package organization
- **Database**: PostgreSQL for persistent data storage
- **APIs**: RESTful integration with Binance and CoinMarketCap
- **LLM**: Local inference server (llama.cpp) with CUDA GPU acceleration
- **Containerization**: Docker Compose for easy deployment

## Technical Highlights

- **Modular Design**: Separated concerns with dedicated packages for LLM client, data loader, and models
- **Error Handling**: Comprehensive error checking and graceful degradation
- **Data Validation**: Input validation and JSON marshaling/unmarshaling
- **Scalable Architecture**: Prepared for multi-coin support and extended time windows

## Data Sources & Analysis

1. **Average Price**: Calculated over configurable minute intervals
2. **Price Change Statistics**: Percentage changes, weighted averages, volume metrics
3. **Candlestick Data**: OHLCV information with 5-minute granularity
4. **Portfolio State**: Current balances and asset distribution
5. **Trading History**: Previous order execution data
6. **Market Sentiment**: Fear & Greed Index classifications

## Use Cases

- **Algorithmic Trading**: Automated decision-making for cryptocurrency trading
- **Market Analysis**: Real-time assessment of Bitcoin market conditions
- **Portfolio Management**: Balance tracking and trade history maintenance
- **Research Tool**: Testing AI-driven trading strategies with historical data

## Technologies Used

- **Backend**: Go 1.24.1
- **Database**: PostgreSQL with pgx/v5 driver
- **AI/ML**: DeepSeek-R1-Distill-Qwen (via llama.cpp)
- **APIs**: Binance REST API, CoinMarketCap API
- **Containerization**: Docker & Docker Compose
- **Cryptography**: HMAC-SHA256 for API authentication

## Project Structure

```
financial_advisor/
├── main.go                    # Application entry point
├── internal/
│   ├── llmClient/             # LLM API client
│   ├── loader/                # Data fetching and storage
│   └── models/                # Data structures
├── sql/                       # Database schema
└── docker-compose.yml         # Container orchestration
```

## Future Enhancements

- Real-time order execution integration with Binance
- Multi-coin trading support
- Advanced technical indicators (RSI, MACD, Bollinger Bands)
- Backtesting framework for strategy validation
- Web dashboard for visualization
- Risk management and stop-loss mechanisms

---

**Status**: Active Development  
**Category**: FinTech, AI/ML, Trading Automation  
**License**: See LICENSE file

