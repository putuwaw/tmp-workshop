CREATE TABLE IF NOT EXISTS transactions (
    id SERIAL PRIMARY KEY,
    transaction_id VARCHAR(255) UNIQUE NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    product_category VARCHAR(255) NOT NULL,
    operator VARCHAR(255) NOT NULL,
    target_number VARCHAR(255) NOT NULL,
    amount DECIMAL(15, 2) NOT NULL,
    payment_method VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
