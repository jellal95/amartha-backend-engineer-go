package converter

import (
	"test-amartha-backend-go-loan-api/internal/entity"
	"test-amartha-backend-go-loan-api/internal/model"
)

func LoanToResponse(loan *entity.Loan) *model.LoanResponse {
	var agreementURL *string
	if loan.AgreementURL.Valid {
		agreementURL = &loan.AgreementURL.String
	}

	return &model.LoanResponse{
		ID:           loan.ID,
		BorrowerID:   loan.BorrowerID,
		Principal:    loan.Principal,
		Rate:         loan.Rate,
		ROI:          loan.ROI,
		AgreementURL: agreementURL,
		State:        loan.State,
	}
}
