# AI-Powered Cryptocurrency Trading Advisor

An intelligent trading bot that leverages Large Language Models to provide automated cryptocurrency investment recommendations by analyzing real-time market data, sentiment indicators, and historical trading patterns.

## Features

- **AI-Driven Decision Making**: Uses DeepSeek-R1-Distill-Qwen model for sophisticated market analysis
- **Multi-Source Data Integration**: Combines Binance API, CoinMarketCap sentiment data, and PostgreSQL storage
- **Comprehensive Market Analysis**: Technical indicators, price statistics, and market sentiment
- **Historical Tracking**: Portfolio balance management and trade history storage

## Architecture

- **Backend**: Go 1.24.1
- **Database**: PostgreSQL
- **LLM**: DeepSeek-R1-Distill-Qwen (via llama.cpp server)
- **APIs**: Binance REST API, CoinMarketCap API
- **Containerization**: Docker Compose

## Setup

1. Set environment variables:
   - `DB_URL`: PostgreSQL connection string
   - `BINANCE_API_KEY`: Binance API key
   - `BINANCE_API_SECRET_KEY`: Binance secret key
   - `COIN_MKT_CAP`: CoinMarketCap API key
   - `LLM_MODEL_PATH` (optional): Path to LLM model file (defaults to `./models/deepseek-r1-14b-Q4_K_M.gguf`)

2. Start services with Docker Compose:
```bash
docker-compose up -d
```

3. Run the application:
```bash
go run main.go
```

## Project Structure

- `main.go`: Application entry point and orchestration
- `internal/llmClient`: LLM API client implementation
- `internal/loader`: Data fetching and storage operations
- `internal/models`: Data structures and type definitions
- `sql/`: Database schema and migrations

## Future Enhancements

- Real-time order execution
- Multi-coin support
- Advanced technical indicators
- Backtesting framework
- Risk management features