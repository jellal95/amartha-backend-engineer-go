CREATE TABLE loan_approvals
(
    id           SERIAL PRIMARY KEY,
    loan_id      VARCHAR(36) REFERENCES loans (id),
    validator_id VARCHAR(36) NOT NULL,
    proof_url    TEXT        NOT NULL,
    approved_at  TIMESTAMP   NOT NULL
);
