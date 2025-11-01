CREATE TABLE IF NOT EXISTS Orders (
    orderId BIGINT PRIMARY KEY,          -- Large integer for orderId
    price DECIMAL(20, 8),                -- Decimal for price with 8 decimal places
    executedQty DECIMAL(20, 8),          -- Decimal for executedQty with 8 decimal places
    status VARCHAR(20),                  -- String for status (e.g., "FILLED")
    type VARCHAR(20),                    -- String for type (e.g., "LIMIT")
    side VARCHAR(10),                    -- String for side (e.g., "BUY")
    stopPrice DECIMAL(20, 8),            -- Decimal for stopPrice with 8 decimal places
    time BIGINT,                         -- Large integer for timestamp
    updateTime BIGINT,                   -- Large integer for update timestamp
    isWorking BOOLEAN                    -- Boolean for isWorking
);

CREATE TABLE IF NOT EXISTS Coins (
    coin_id BIGINT PRIMARY KEY,
    name VARCHAR(8) NOT NULL
);

INSERT INTO Coins VALUES (1, 'BTC') ON CONFLICT (coin_id) DO NOTHING;

INSERT INTO Coins VALUES (2, 'USDT') ON CONFLICT (coin_id) DO NOTHING;

CREATE TABLE IF NOT EXISTS Wallets (
    wallet_id BIGINT PRIMARY KEY,
    name VARCHAR(8) NOT NULL
);

INSERT INTO Wallets VALUES(1, 'Spot') ON CONFLICT (wallet_id) DO NOTHING;

CREATE TABLE IF NOT EXISTS Balances (
    coin_id INT REFERENCES Coins(coin_id) NOT NULL,
    wallet_id INT REFERENCES Wallets(wallet_id) NOT NULL,
    activate BOOLEAN NOT NULL,
    balance DECIMAL(20, 8) NOT NULL,
    time BIGINT NOT NULL,
    PRIMARY KEY (coin_id, wallet_id)
);
