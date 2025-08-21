package repository

import (
	"test-amartha-backend-go-loan-api/internal/entity"

	"github.com/sirupsen/logrus"
)

type ApprovalRepository struct {
	Repository[entity.LoanApproval]
	Log *logrus.Logger
}

func NewApprovalRepository(log *logrus.Logger) *ApprovalRepository {
	return &ApprovalRepository{Log: log}
}
