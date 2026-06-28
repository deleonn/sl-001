package handler

import (
	"errors"
	"net/http"
	"strings"

	"backend/internal/model"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// contains checks if s contains substr.
func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}

// CalculateHandler handles POST /api/v1/calculate requests.
//
// @Summary      Perform a calculation
// @Description  Execute a supported arithmetic operation with the given operands
// @Tags         calculate
// @Accept       json
// @Produce      json
// @Param        request body     model.CalculateRequest true "Calculation request"
// @Success      200  {object} model.CalculateResponse
// @Failure      400  {object} model.ErrorResponse
// @Router       /api/v1/calculate [post]
func CalculateHandler(c *gin.Context) {
	var req model.CalculateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error: "invalid request body: " + err.Error(),
			Code:  "INVALID_REQUEST",
		})
		return
	}

	if err := req.Validate(); err != nil {
		code := validationErrorCode(err)
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error: err.Error(),
			Code:  code,
		})
		return
	}

	precision := req.DefaultPrecision()
	var a, b float64
	if len(req.Operands) >= 2 {
		a, b = req.Operands[0], req.Operands[1]
	} else {
		a = req.Operands[0]
	}
	result, err := service.Execute(req.Operation, a, b, precision)
	if err != nil {
		code := serviceErrorCode(err)
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error: err.Error(),
			Code:  code,
		})
		return
	}

	c.JSON(http.StatusOK, model.CalculateResponse{
		Result:    result,
		Operation: req.Operation,
		Operands:  req.Operands,
	})
}

// HealthHandler handles GET /api/v1/health requests.
//
// @Summary      Health check
// @Description  Returns the service health status
// @Tags         health
// @Produce      json
// @Success      200  {object} map[string]string
// @Router       /api/v1/health [get]
func HealthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// validationErrorCode maps validation errors to machine-readable error codes.
func validationErrorCode(err error) string {
	msg := err.Error()
	if contains(msg, "invalid operation") {
		return "INVALID_OPERATION"
	}
	if contains(msg, "requires") {
		return "WRONG_OPERAND_COUNT"
	}
	if contains(msg, "precision") {
		return "INVALID_PRECISION"
	}
	if contains(msg, "not a valid number") {
		return "INVALID_OPERAND"
	}
	return "VALIDATION_ERROR"
}

// serviceErrorCode maps service-layer errors to machine-readable error codes.
func serviceErrorCode(err error) string {
	if errors.Is(err, service.ErrDivisionByZero) {
		return "DIVISION_BY_ZERO"
	}
	if errors.Is(err, service.ErrNegativeSqrt) {
		return "NEGATIVE_SQRT"
	}
	if errors.Is(err, service.ErrOverflow) {
		return "OVERFLOW"
	}
	return "CALCULATION_ERROR"
}
