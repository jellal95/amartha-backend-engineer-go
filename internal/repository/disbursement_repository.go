package repository

import (
	"test-amartha-backend-go-loan-api/internal/entity"

	"github.com/sirupsen/logrus"
)

type DisbursementRepository struct {
	Repository[entity.LoanDisbursement]
	Log *logrus.Logger
}

func NewDisbursementRepository(log *logrus.Logger) *DisbursementRepository {
	return &DisbursementRepository{Log: log}
}
