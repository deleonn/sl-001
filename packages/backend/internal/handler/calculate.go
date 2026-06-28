package handler

import (
	"errors"
	"net/http"

	"backend/internal/model"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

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
			Error: "The request body is missing required fields.",
			Code:  "INVALID_REQUEST",
		})
		return
	}

	if err := req.Validate(); err != nil {
		var validationErr *model.ValidationError
		if errors.As(err, &validationErr) {
			c.JSON(http.StatusBadRequest, model.ErrorResponse{
				Error: validationErr.Message,
				Code:  validationErr.Code,
			})
			return
		}
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error: "The request contains invalid values.",
			Code:  "VALIDATION_ERROR",
		})
		return
	}

	precision := req.DefaultPrecision()
	result, err := service.Execute(req.Operation, req.Operands, precision)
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
