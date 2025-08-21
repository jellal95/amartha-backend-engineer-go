CREATE TABLE investments
(
    id          SERIAL PRIMARY KEY,
    loan_id     VARCHAR(36) REFERENCES loans (id),
    investor_id VARCHAR(36)    NOT NULL,
    amount      DECIMAL(18, 2) NOT NULL,
    invested_at TIMESTAMP      NOT NULL DEFAULT NOW()
);
