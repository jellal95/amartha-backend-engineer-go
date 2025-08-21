package entity

import "time"

type LoanDisbursement struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	LoanID      string    `gorm:"column:loan_id;type:varchar(36)" json:"loan_id"`
	OfficerID   string    `gorm:"column:officer_id;type:varchar(36);not null" json:"officer_id"`
	DocURL      string    `gorm:"column:doc_url;type:text;not null" json:"doc_url"`
	DisbursedAt time.Time `gorm:"column:disbursed_at;type:timestamp;not null" json:"disbursed_at"`
}

func (LoanDisbursement) TableName() string { return "loan_disbursements" }
