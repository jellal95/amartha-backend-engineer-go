package usecase

import (
	"context"
	"database/sql"
	"errors"
	"test-amartha-backend-go-loan-api/internal/entity"
	"test-amartha-backend-go-loan-api/internal/model"
	"test-amartha-backend-go-loan-api/internal/model/converter"
	"test-amartha-backend-go-loan-api/internal/repository"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type LoanUseCase struct {
	DB                     *gorm.DB
	Log                    *logrus.Logger
	Validate               *validator.Validate
	LoanRepository         *repository.LoanRepository
	ApprovalRepository     *repository.ApprovalRepository
	InvestmentRepository   *repository.InvestmentRepository
	DisbursementRepository *repository.DisbursementRepository
}

func NewLoanUseCase(db *gorm.DB, logger *logrus.Logger, validate *validator.Validate,
	loanRepository *repository.LoanRepository,
	approvalRepository *repository.ApprovalRepository,
	investmentRepository *repository.InvestmentRepository,
	disbursementRepository *repository.DisbursementRepository) *LoanUseCase {
	return &LoanUseCase{
		DB:                     db,
		Log:                    logger,
		Validate:               validate,
		LoanRepository:         loanRepository,
		ApprovalRepository:     approvalRepository,
		InvestmentRepository:   investmentRepository,
		DisbursementRepository: disbursementRepository,
	}
}

func (c *LoanUseCase) Create(ctx context.Context, request *model.CreateLoanRequest) (*model.LoanResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := c.Validate.Struct(request); err != nil {
		c.Log.WithError(err).Error("error validating request body")
		return nil, fiber.ErrBadRequest
	}

	loan := &entity.Loan{
		ID:           uuid.New().String(),
		BorrowerID:   request.BorrowerID,
		Principal:    request.Principal,
		Rate:         request.Rate,
		ROI:          request.ROI,
		AgreementURL: sql.NullString{Valid: false},
		State:        string(entity.LoanStateProposed),
	}

	if err := c.LoanRepository.Create(tx, loan); err != nil {
		c.Log.WithError(err).Error("error creating loan")
		return nil, fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.WithError(err).Error("error creating loan")
		return nil, fiber.ErrInternalServerError
	}

	return converter.LoanToResponse(loan), nil
}

func (c *LoanUseCase) Search(ctx context.Context, request *model.SearchLoanRequest) ([]model.LoanResponse, int64, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := c.Validate.Struct(request); err != nil {
		c.Log.WithError(err).Error("error validating request body")
		return nil, 0, fiber.ErrBadRequest
	}

	loans, total, err := c.LoanRepository.Search(tx, request)
	if err != nil {
		c.Log.WithError(err).Error("error getting loans")
		return nil, 0, fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.WithError(err).Error("error getting loans")
		return nil, 0, fiber.ErrInternalServerError
	}

	responses := make([]model.LoanResponse, len(loans))
	for i, contact := range loans {
		responses[i] = *converter.LoanToResponse(&contact)
	}

	return responses, total, nil
}

func (c *LoanUseCase) GetByID(ctx context.Context, loanID string) (*model.LoanResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	loan := new(entity.Loan)
	if err := c.LoanRepository.FindById(tx, loan, loanID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fiber.ErrNotFound
		}
		c.Log.WithError(err).Error("error getting loan by id")
		return nil, fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		c.Log.WithError(err).Error("error getting loan by id")
		return nil, fiber.ErrInternalServerError
	}

	return converter.LoanToResponse(loan), nil
}

func (c *LoanUseCase) Approve(ctx context.Context, loanID string, req *model.ApproveLoanRequest) (*model.LoanResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := c.Validate.Struct(req); err != nil {
		return nil, fiber.ErrBadRequest
	}

	loan := new(entity.Loan)
	if err := c.LoanRepository.FindById(tx, loan, loanID); err != nil {
		c.Log.WithError(err).Error("error getting loan by id")
		return nil, fiber.ErrNotFound
	}

	if loan.State != string(entity.LoanStateProposed) {
		return nil, fiber.NewError(fiber.StatusBadRequest, "loan not in proposed state")
	}

	approvedAt := time.Now()
	if req.ApprovedAt != 0 {
		approvedAt = time.Unix(req.ApprovedAt, 0)
	}

	approval := &entity.LoanApproval{
		LoanID:      loan.ID,
		ValidatorID: req.ValidatorID,
		ProofURL:    req.ProofURL,
		ApprovedAt:  approvedAt,
	}

	if err := c.ApprovalRepository.Create(tx, approval); err != nil {
		return nil, fiber.ErrInternalServerError
	}

	loan.State = string(entity.LoanStateApproved)
	if err := c.LoanRepository.Update(tx, loan); err != nil {
		return nil, fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fiber.ErrInternalServerError
	}

	return converter.LoanToResponse(loan), nil
}

func (c *LoanUseCase) Invest(ctx context.Context, loanID string, req *model.InvestLoanRequest) (*model.LoanResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := c.Validate.Struct(req); err != nil {
		return nil, fiber.ErrBadRequest
	}

	loan := new(entity.Loan)
	if err := c.LoanRepository.FindById(tx, loan, loanID); err != nil {
		return nil, fiber.ErrNotFound
	}

	if loan.State != string(entity.LoanStateApproved) && loan.State != string(entity.LoanStateInvested) {
		return nil, fiber.NewError(fiber.StatusBadRequest, "loan not in approved/invested state")
	}

	totalInvested, err := c.InvestmentRepository.GetTotalByLoanID(tx, loan.ID)
	if err != nil {
		return nil, fiber.ErrInternalServerError
	}

	if totalInvested+req.Amount > loan.Principal {
		return nil, fiber.NewError(fiber.StatusBadRequest, "investment exceeds principal")
	}

	investmentAt := time.Now()
	if req.InvestmentAt != 0 {
		investmentAt = time.Unix(req.InvestmentAt, 0)
	}

	inv := &entity.Investment{
		LoanID:     loan.ID,
		InvestorID: req.InvestorID,
		Amount:     req.Amount,
		InvestedAt: investmentAt,
	}

	if err := c.InvestmentRepository.Create(tx, inv); err != nil {
		return nil, fiber.ErrInternalServerError
	}

	totalInvested += req.Amount
	if totalInvested == loan.Principal {
		loan.State = string(entity.LoanStateInvested)
		if err := c.LoanRepository.Update(tx, loan); err != nil {
			return nil, fiber.ErrInternalServerError
		}
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fiber.ErrInternalServerError
	}

	return converter.LoanToResponse(loan), nil
}

func (c *LoanUseCase) Disburse(ctx context.Context, loanID string, req *model.DisburseLoanRequest) (*model.LoanResponse, error) {
	tx := c.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := c.Validate.Struct(req); err != nil {
		return nil, fiber.ErrBadRequest
	}

	loan := new(entity.Loan)
	if err := c.LoanRepository.FindById(tx, loan, loanID); err != nil {
		return nil, fiber.ErrNotFound
	}

	if loan.State != string(entity.LoanStateInvested) {
		return nil, fiber.NewError(fiber.StatusBadRequest, "loan not in invested state")
	}

	dt := time.Now()
	if req.DisbursedAt != 0 {
		dt = time.Unix(req.DisbursedAt, 0)
	}

	disb := &entity.LoanDisbursement{
		LoanID:      loan.ID,
		OfficerID:   req.OfficerID,
		DocURL:      req.DocURL,
		DisbursedAt: dt,
	}

	if err := c.DisbursementRepository.Create(tx, disb); err != nil {
		return nil, fiber.ErrInternalServerError
	}

	loan.State = string(entity.LoanStateDisbursed)
	if err := c.LoanRepository.Update(tx, loan); err != nil {
		return nil, fiber.ErrInternalServerError
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fiber.ErrInternalServerError
	}

	return converter.LoanToResponse(loan), nil
}
