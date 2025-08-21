package entity

import "time"

type Investment struct {
	ID         int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	LoanID     string    `gorm:"column:loan_id;type:varchar(36)" json:"loan_id"`
	InvestorID string    `gorm:"column:investor_id;type:varchar(36);not null" json:"investor_id"`
	Amount     float64   `gorm:"column:amount;type:decimal(18,2);not null" json:"amount"`
	InvestedAt time.Time `gorm:"column:invested_at;type:timestamp;not null" json:"invested_at"`
}

func (Investment) TableName() string { return "investments" }
