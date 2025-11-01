# AI-Powered Cryptocurrency Trading Advisor

**Tech Stack**: Go, PostgreSQL, Docker, DeepSeek LLM, Binance API, CoinMarketCap API

An intelligent trading automation system that leverages Large Language Models to generate cryptocurrency investment recommendations. The bot analyzes real-time market data from multiple sources including price statistics, candlestick charts, market sentiment, and trading history to make AI-driven buy/sell/hold decisions.

**Key Features**:
- Real-time market data integration from Binance and CoinMarketCap
- DeepSeek-R1 LLM for sophisticated market analysis and decision-making
- PostgreSQL database for trade history and portfolio tracking
- Configurable analysis windows and trading parameters
- Structured JSON responses with reasoning behind each recommendation

**Technical Highlights**:
- Modular Go architecture with separated concerns (LLM client, data loader, models)
- RESTful API integration with authentication and error handling
- Docker Compose setup for easy deployment
- CUDA-accelerated local LLM inference server

**Use Case**: Automated cryptocurrency trading, market analysis, and portfolio management for Bitcoin/USDT pairs with potential for multi-coin expansion.

