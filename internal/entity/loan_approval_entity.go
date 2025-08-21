package entity

import "time"

type LoanApproval struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	LoanID      string    `gorm:"column:loan_id;type:varchar(36)" json:"loan_id"`
	ValidatorID string    `gorm:"column:validator_id;type:varchar(36);not null" json:"validator_id"`
	ProofURL    string    `gorm:"column:proof_url;type:text;not null" json:"proof_url"`
	ApprovedAt  time.Time `gorm:"column:approved_at;type:timestamp;not null" json:"approved_at"`
}

func (LoanApproval) TableName() string { return "loan_approvals" }
