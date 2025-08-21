package model

type CreateLoanRequest struct {
	BorrowerID string  `json:"borrower_id" validate:"required,max=36"`
	Principal  float64 `json:"principal" validate:"required,gt=0"`
	Rate       float64 `json:"rate" validate:"required,gte=0"`
	ROI        float64 `json:"roi" validate:"required,gte=0"`
}

type ApproveLoanRequest struct {
	LoanID      string `json:"-" validate:"required,max=36"`
	ValidatorID string `json:"validator_id" validate:"required,max=36"`
	ProofURL    string `json:"proof_url" validate:"required,url"`
	ApprovedAt  int64  `json:"approved_at" validate:"omitempty"`
}

type InvestLoanRequest struct {
	LoanID       string  `json:"-" validate:"required,max=36"`
	InvestorID   string  `json:"investor_id" validate:"required,max=36"`
	Amount       float64 `json:"amount" validate:"required,gt=0"`
	InvestmentAt int64   `json:"investment_at" validate:"omitempty"`
}

type DisburseLoanRequest struct {
	LoanID      string `json:"-" validate:"required,max=36"`
	OfficerID   string `json:"officer_id" validate:"required,max=36"`
	DocURL      string `json:"doc_url" validate:"required,url"`
	DisbursedAt int64  `json:"disbursed_at" validate:"omitempty"`
}

type SearchLoanRequest struct {
	State string `json:"state" validate:"omitempty,oneof=proposed approved invested disbursed"`
	Page  int    `json:"page" validate:"min=1"`
	Size  int    `json:"size" validate:"min=1,max=100"`
}

type LoanResponse struct {
	ID           string  `json:"id"`
	BorrowerID   string  `json:"borrower_id"`
	Principal    float64 `json:"principal"`
	Rate         float64 `json:"rate"`
	ROI          float64 `json:"roi"`
	AgreementURL *string `json:"agreement_url,omitempty"`
	State        string  `json:"state"`
	Invested     float64 `json:"invested"`
	Remaining    float64 `json:"remaining"`
}
