package repository

import (
	"database/sql"
	"test-amartha-backend-go-loan-api/internal/entity"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type InvestmentRepository struct {
	Repository[entity.Investment]
	Log *logrus.Logger
}

func NewInvestmentRepository(log *logrus.Logger) *InvestmentRepository {
	return &InvestmentRepository{Log: log}
}

func (r *InvestmentRepository) GetTotalByLoanID(tx *gorm.DB, loanID string) (float64, error) {
	var total sql.NullFloat64

	err := tx.Model(&entity.Investment{}).
		Select("COALESCE(SUM(amount), 0)").
		Where("loan_id = ?", loanID).
		Scan(&total).Error

	if err != nil {
		return 0, err
	}

	if !total.Valid {
		return 0, nil
	}

	return total.Float64, nil
}
