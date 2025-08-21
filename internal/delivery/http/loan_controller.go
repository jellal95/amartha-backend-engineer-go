package http

import (
	"fmt"
	"math"
	"test-amartha-backend-go-loan-api/internal/model"
	"test-amartha-backend-go-loan-api/internal/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

type LoanController struct {
	UseCase *usecase.LoanUseCase
	Log     *logrus.Logger
}

func NewLoanController(useCase *usecase.LoanUseCase, log *logrus.Logger) *LoanController {
	return &LoanController{UseCase: useCase, Log: log}
}

func (c *LoanController) Create(ctx *fiber.Ctx) error {
	request := new(model.CreateLoanRequest)
	if err := ctx.BodyParser(request); err != nil {
		c.Log.WithError(err).Error("error parsing request body")
		return fiber.ErrBadRequest
	}

	response, err := c.UseCase.Create(ctx.UserContext(), request)
	if err != nil {
		c.Log.WithError(err).Error("error creating loan")
		return err
	}

	ctx.Location(fmt.Sprintf("/api/loans/%s", response.ID))
	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[*model.LoanResponse]{Data: response})
}

func (c *LoanController) List(ctx *fiber.Ctx) error {
	request := &model.SearchLoanRequest{
		State: ctx.Query("state", ""),
		Page:  ctx.QueryInt("page", 1),
		Size:  ctx.QueryInt("size", 10),
	}

	responses, total, err := c.UseCase.Search(ctx.UserContext(), request)
	if err != nil {
		c.Log.WithError(err).Error("error searching loan")
		return err
	}

	paging := &model.PageMetadata{
		Page:      request.Page,
		Size:      request.Size,
		TotalItem: total,
		TotalPage: int64(math.Ceil(float64(total) / float64(request.Size))),
	}

	return ctx.JSON(model.WebResponse[[]model.LoanResponse]{
		Data:   responses,
		Paging: paging,
	})
}

func (c *LoanController) GetByID(ctx *fiber.Ctx) error {
	loanID := ctx.Params("id")
	response, err := c.UseCase.GetByID(ctx.UserContext(), loanID)
	if err != nil {
		c.Log.WithError(err).Error("error getting loan by id")
		return err
	}

	return ctx.JSON(model.WebResponse[*model.LoanResponse]{Data: response})
}

func (c *LoanController) Approve(ctx *fiber.Ctx) error {
	loanID := ctx.Params("id")
	request := new(model.ApproveLoanRequest)
	request.LoanID = loanID

	if err := ctx.BodyParser(request); err != nil {
		c.Log.WithError(err).Error("error parsing request body")
		return fiber.ErrBadRequest
	}

	response, err := c.UseCase.Approve(ctx.UserContext(), loanID, request)
	if err != nil {
		c.Log.WithError(err).Error("error approving loan")
		return err
	}

	return ctx.JSON(model.WebResponse[*model.LoanResponse]{Data: response})
}

func (c *LoanController) Invest(ctx *fiber.Ctx) error {
	loanID := ctx.Params("id")
	request := new(model.InvestLoanRequest)
	request.LoanID = loanID

	if err := ctx.BodyParser(request); err != nil {
		c.Log.WithError(err).Error("error parsing request body")
		return fiber.ErrBadRequest
	}

	response, err := c.UseCase.Invest(ctx.UserContext(), loanID, request)
	if err != nil {
		c.Log.WithError(err).Error("error investing loan")
		return err
	}

	return ctx.JSON(model.WebResponse[*model.LoanResponse]{Data: response})
}

func (c *LoanController) Disburse(ctx *fiber.Ctx) error {
	loanID := ctx.Params("id")
	request := new(model.DisburseLoanRequest)
	request.LoanID = loanID

	if err := ctx.BodyParser(request); err != nil {
		c.Log.WithError(err).Error("error parsing request body")
		return fiber.ErrBadRequest
	}

	response, err := c.UseCase.Disburse(ctx.UserContext(), loanID, request)
	if err != nil {
		c.Log.WithError(err).Error("error disbursing loan")
		return err
	}

	return ctx.JSON(model.WebResponse[*model.LoanResponse]{Data: response})
}
