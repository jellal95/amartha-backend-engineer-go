package test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"test-amartha-backend-go-loan-api/internal/model"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

var lastLoanID string
var lastLoanPrincipal float64

// setup & teardown
func setupTest(t *testing.T) {
	//ClearAll()
}

func TestCreateLoan(t *testing.T) {
	setupTest(t)

	requestBody := model.CreateLoanRequest{
		BorrowerID: "B1",
		Principal:  10000000,
		Rate:       0.1,
		ROI:        0.05,
	}
	bodyJson, _ := json.Marshal(requestBody)

	req := httptest.NewRequest(http.MethodPost, "/api/loans", strings.NewReader(string(bodyJson)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.Nil(t, err)

	bytes, _ := io.ReadAll(resp.Body)
	responseBody := new(model.WebResponse[model.LoanResponse])
	_ = json.Unmarshal(bytes, responseBody)

	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Equal(t, requestBody.BorrowerID, responseBody.Data.BorrowerID)
	assert.Equal(t, requestBody.Principal, responseBody.Data.Principal)
	assert.Equal(t, "proposed", responseBody.Data.State)
	assert.NotEmpty(t, responseBody.Data.ID)

	lastLoanID = responseBody.Data.ID
	lastLoanPrincipal = responseBody.Data.Principal
}

func TestApproveLoan(t *testing.T) {
	TestCreateLoan(t)

	requestBody := model.ApproveLoanRequest{
		LoanID:      lastLoanID, // penting: inject loan id ke struct
		ValidatorID: "EMP1",
		ProofURL:    "http://proof.com/img.jpg",
		ApprovedAt:  time.Now().Unix(),
	}
	bodyJson, _ := json.Marshal(requestBody)

	req := httptest.NewRequest(http.MethodPost, "/api/loans/"+lastLoanID+"/approve", strings.NewReader(string(bodyJson)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.Nil(t, err)

	bytes, _ := io.ReadAll(resp.Body)
	responseBody := new(model.WebResponse[model.LoanResponse])
	_ = json.Unmarshal(bytes, responseBody)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "approved", responseBody.Data.State)
}

func TestInvestLoan(t *testing.T) {
	TestApproveLoan(t)

	requestBody := model.InvestLoanRequest{
		LoanID:     lastLoanID, // inject loan id
		InvestorID: "INV1",
		Amount:     lastLoanPrincipal,
	}
	bodyJson, _ := json.Marshal(requestBody)

	req := httptest.NewRequest(http.MethodPost, "/api/loans/"+lastLoanID+"/invest", strings.NewReader(string(bodyJson)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.Nil(t, err)

	bytes, _ := io.ReadAll(resp.Body)
	responseBody := new(model.WebResponse[model.LoanResponse])
	_ = json.Unmarshal(bytes, responseBody)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "invested", responseBody.Data.State)
	assert.Equal(t, lastLoanPrincipal, responseBody.Data.Principal)
}

func TestDisburseLoan(t *testing.T) {
	TestInvestLoan(t)

	requestBody := model.DisburseLoanRequest{
		LoanID:      lastLoanID, // inject loan id
		OfficerID:   "EMP2",
		DocURL:      "http://agreement.com/agreement.pdf",
		DisbursedAt: time.Now().Unix(),
	}
	bodyJson, _ := json.Marshal(requestBody)

	req := httptest.NewRequest(http.MethodPost, "/api/loans/"+lastLoanID+"/disburse", strings.NewReader(string(bodyJson)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.Nil(t, err)

	bytes, _ := io.ReadAll(resp.Body)
	responseBody := new(model.WebResponse[model.LoanResponse])
	_ = json.Unmarshal(bytes, responseBody)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "disbursed", responseBody.Data.State)
}

func TestGetLoanNotFound(t *testing.T) {
	setupTest(t)

	req := httptest.NewRequest(http.MethodGet, "/api/loans/"+uuid.NewString(), nil)
	req.Header.Set("Accept", "application/json")

	resp, err := app.Test(req)
	assert.Nil(t, err)

	bytes, _ := io.ReadAll(resp.Body)
	responseBody := new(model.WebResponse[model.LoanResponse])
	_ = json.Unmarshal(bytes, responseBody)

	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.NotNil(t, responseBody.Errors)
}
