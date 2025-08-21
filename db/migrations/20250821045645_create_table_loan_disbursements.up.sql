CREATE TABLE loan_disbursements
(
    id           SERIAL PRIMARY KEY,
    loan_id      VARCHAR(36) REFERENCES loans (id),
    officer_id   VARCHAR(36) NOT NULL,
    doc_url      TEXT        NOT NULL,
    disbursed_at TIMESTAMP   NOT NULL
);
