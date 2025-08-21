package entity

import (
	"database/sql"
)

type LoanState string

const (
	LoanStateProposed  LoanState = "proposed"
	LoanStateApproved  LoanState = "approved"
	LoanStateInvested  LoanState = "invested"
	LoanStateDisbursed LoanState = "disbursed"
)

type Loan struct {
	ID           string         `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	BorrowerID   string         `gorm:"column:borrower_id;type:varchar(36);not null" json:"borrower_id"`
	Principal    float64        `gorm:"column:principal;type:decimal(18,2);not null" json:"principal"`
	Rate         float64        `gorm:"column:rate;type:decimal(5,2);not null" json:"rate"`
	ROI          float64        `gorm:"column:roi;type:decimal(5,2);not null" json:"roi"`
	AgreementURL sql.NullString `gorm:"column:agreement_url" json:"agreement_url"`
	State        string         `gorm:"column:state;type:varchar(20);not null;default:proposed" json:"state"`
}

func (c *Loan) TableName() string {
	return "loans"
}
