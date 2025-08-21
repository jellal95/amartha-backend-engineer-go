package repository

import (
	"test-amartha-backend-go-loan-api/internal/entity"
	"test-amartha-backend-go-loan-api/internal/model"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type LoanRepository struct {
	Repository[entity.Loan]
	Log *logrus.Logger
}

func NewLoanRepository(log *logrus.Logger) *LoanRepository {
	return &LoanRepository{Log: log}
}

func (r *LoanRepository) Search(db *gorm.DB, request *model.SearchLoanRequest) ([]entity.Loan, int64, error) {
	var loans []entity.Loan
	page := request.Page
	if page < 1 {
		page = 1
	}
	size := request.Size
	if size <= 0 {
		size = 10
	}
	if err := db.Scopes(r.FilterLoan(request)).Order("created_at DESC").Offset((page - 1) * size).Limit(size).Find(&loans).Error; err != nil {
		return nil, 0, err
	}
	var total int64 = 0
	if err := db.Model(&entity.Loan{}).Scopes(r.FilterLoan(request)).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	return loans, total, nil
}

func (r *LoanRepository) FilterLoan(request *model.SearchLoanRequest) func(tx *gorm.DB) *gorm.DB {
	return func(tx *gorm.DB) *gorm.DB {
		if state := request.State; state != "" {
			tx = tx.Where("state = ?", state)
		}
		return tx
	}
}
