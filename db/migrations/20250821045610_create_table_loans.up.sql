CREATE TABLE loans
(
    id            VARCHAR(36) PRIMARY KEY,
    borrower_id   VARCHAR(36)    NOT NULL,
    principal     DECIMAL(18, 2) NOT NULL,
    rate          DECIMAL(5, 2)  NOT NULL,
    roi           DECIMAL(5, 2)  NOT NULL,
    agreement_url TEXT,
    state         VARCHAR(20)    NOT NULL DEFAULT 'proposed'
);