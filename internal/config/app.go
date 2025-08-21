package config

import (
	"test-amartha-backend-go-loan-api/internal/delivery/http"
	"test-amartha-backend-go-loan-api/internal/delivery/http/route"
	"test-amartha-backend-go-loan-api/internal/repository"
	"test-amartha-backend-go-loan-api/internal/usecase"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB       *gorm.DB
	App      *fiber.App
	Log      *logrus.Logger
	Validate *validator.Validate
	Config   *viper.Viper
}

func Bootstrap(config *BootstrapConfig) {
	// setup repositories
	loanRepository := repository.NewLoanRepository(config.Log)
	approvalRepository := repository.NewApprovalRepository(config.Log)
	investmentRepository := repository.NewInvestmentRepository(config.Log)
	disbursementRepository := repository.NewDisbursementRepository(config.Log)

	// setup use cases
	contactUseCase := usecase.NewLoanUseCase(config.DB, config.Log, config.Validate, loanRepository, approvalRepository, investmentRepository, disbursementRepository)

	// setup controller
	contactController := http.NewLoanController(contactUseCase, config.Log)

	routeConfig := route.RouteConfig{
		App:            config.App,
		LoanController: contactController,
	}

	routeConfig.Setup()
}
