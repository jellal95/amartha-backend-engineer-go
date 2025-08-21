package test

import (
	"strconv"
	"test-amartha-backend-go-loan-api/internal/entity"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func ClearAll() {
	ClearLoanDisbursements()
	ClearInvestments()
	ClearLoanApprovals()
	ClearLoans()
}

func ClearLoans() {
	err := db.Where("id IS NOT NULL").Delete(&entity.Loan{}).Error
	if err != nil {
		log.Fatalf("Failed clear loan data: %+v", err)
	}
}

func ClearLoanApprovals() {
	err := db.Where("id IS NOT NULL").Delete(&entity.LoanApproval{}).Error
	if err != nil {
		log.Fatalf("Failed clear loan approval data: %+v", err)
	}
}

func ClearInvestments() {
	err := db.Where("id IS NOT NULL").Delete(&entity.Investment{}).Error
	if err != nil {
		log.Fatalf("Failed clear investment data: %+v", err)
	}
}

func ClearLoanDisbursements() {
	err := db.Where("id IS NOT NULL").Delete(&entity.LoanDisbursement{}).Error
	if err != nil {
		log.Fatalf("Failed clear loan disbursement data: %+v", err)
	}
}

func CreateLoans(total int) []*entity.Loan {
	loans := make([]*entity.Loan, 0)
	for i := 0; i < total; i++ {
		loan := &entity.Loan{
			ID:         uuid.NewString(),
			BorrowerID: "B" + strconv.Itoa(i+1),
			Principal:  float64(1000000 * (i + 1)),
			Rate:       0.1,
			ROI:        0.05,
			State:      "proposed",
		}
		err := db.Create(loan).Error
		if err != nil {
			log.Fatalf("Failed create loan data: %+v", err)
		}
		loans = append(loans, loan)
	}
	return loans
}

func GetFirstLoan(t *testing.T) *entity.Loan {
	loan := new(entity.Loan)
	err := db.First(loan).Error
	assert.Nil(t, err)
	return loan
}

func GetFirstLoanApproval(t *testing.T, loan *entity.Loan) *entity.LoanApproval {
	approval := new(entity.LoanApproval)
	err := db.Where("loan_id = ?", loan.ID).First(approval).Error
	assert.Nil(t, err)
	return approval
}

func GetFirstInvestment(t *testing.T, loan *entity.Loan) *entity.Investment {
	invest := new(entity.Investment)
	err := db.Where("loan_id = ?", loan.ID).First(invest).Error
	assert.Nil(t, err)
	return invest
}

func GetFirstLoanDisbursement(t *testing.T, loan *entity.Loan) *entity.LoanDisbursement {
	disbursement := new(entity.LoanDisbursement)
	err := db.Where("loan_id = ?", loan.ID).First(disbursement).Error
	assert.Nil(t, err)
	return disbursement
}
