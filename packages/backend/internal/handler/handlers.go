package handler

import (
	"errors"
	"net/http"

	"backend/internal/model"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

// HealthHandler handles GET /api/v1/health requests.
//
// @Summary      Health check
// @Description  Returns the service health status
// @Tags         health
// @Produce      json
// @Success      200  {object} map[string]string
// @Router       /health [get]
func HealthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// addHandler handles POST /api/v1/add requests.
//
// @Summary      Add two numbers
// @Description  Returns the sum of the two operands
// @Tags         calculate
// @Accept       json
// @Produce      json
// @Param        request body     model.CalculateRequest true "Calculation request (operation is inferred from URL path)"
// @Success      200  {object} model.CalculateResponse
// @Failure      400  {object} model.ErrorResponse
// @Router       /add [post]
func addHandler(c *gin.Context) {
	handleOperation(c, "add")
}

// subtractHandler handles POST /api/v1/subtract requests.
//
// @Summary      Subtract two numbers
// @Description  Returns the difference of the two operands (a - b)
// @Tags         calculate
// @Accept       json
// @Produce      json
// @Param        request body     model.CalculateRequest true "Calculation request (operation is inferred from URL path)"
// @Success      200  {object} model.CalculateResponse
// @Failure      400  {object} model.ErrorResponse
// @Router       /subtract [post]
func subtractHandler(c *gin.Context) {
	handleOperation(c, "subtract")
}

// multiplyHandler handles POST /api/v1/multiply requests.
//
// @Summary      Multiply two numbers
// @Description  Returns the product of the two operands
// @Tags         calculate
// @Accept       json
// @Produce      json
// @Param        request body     model.CalculateRequest true "Calculation request (operation is inferred from URL path)"
// @Success      200  {object} model.CalculateResponse
// @Failure      400  {object} model.ErrorResponse
// @Router       /multiply [post]
func multiplyHandler(c *gin.Context) {
	handleOperation(c, "multiply")
}

// divideHandler handles POST /api/v1/divide requests.
//
// @Summary      Divide two numbers
// @Description  Returns the quotient of the two operands (a / b)
// @Tags         calculate
// @Accept       json
// @Produce      json
// @Param        request body     model.CalculateRequest true "Calculation request (operation is inferred from URL path)"
// @Success      200  {object} model.CalculateResponse
// @Failure      400  {object} model.ErrorResponse
// @Router       /divide [post]
func divideHandler(c *gin.Context) {
	handleOperation(c, "divide")
}

// powerHandler handles POST /api/v1/power requests.
//
// @Summary      Raise a to the power of b
// @Description  Returns a raised to the power of b
// @Tags         calculate
// @Accept       json
// @Produce      json
// @Param        request body     model.CalculateRequest true "Calculation request (operation is inferred from URL path)"
// @Success      200  {object} model.CalculateResponse
// @Failure      400  {object} model.ErrorResponse
// @Router       /power [post]
func powerHandler(c *gin.Context) {
	handleOperation(c, "power")
}

// sqrtHandler handles POST /api/v1/sqrt requests.
//
// @Summary      Square root
// @Description  Returns the square root of the single operand
// @Tags         calculate
// @Accept       json
// @Produce      json
// @Param        request body     model.CalculateRequest true "Calculation request (operation is inferred from URL path)"
// @Success      200  {object} model.CalculateResponse
// @Failure      400  {object} model.ErrorResponse
// @Router       /sqrt [post]
func sqrtHandler(c *gin.Context) {
	handleOperation(c, "sqrt")
}

// percentageHandler handles POST /api/v1/percentage requests.
//
// @Summary      Percentage
// @Description  Returns b% of a (for example, 20% of 50 = 10)
// @Tags         calculate
// @Accept       json
// @Produce      json
// @Param        request body     model.CalculateRequest true "Calculation request (operation is inferred from URL path)"
// @Success      200  {object} model.CalculateResponse
// @Failure      400  {object} model.ErrorResponse
// @Router       /percentage [post]
func percentageHandler(c *gin.Context) {
	handleOperation(c, "percentage")
}

// handleOperation is the shared handler logic for all per-operation endpoints.
// The operation is determined by the URL path (not the request body).
func handleOperation(c *gin.Context, operation string) {
	var req model.CalculateRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error: "The request body is missing required fields.",
			Code:  "INVALID_REQUEST",
		})
		return
	}

	err = req.Validate(operation)
	if err != nil {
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
	result, err := service.Execute(operation, req.Operands, precision)

	if err != nil {
		code := serviceErrorCode(err)
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error: err.Error(),
			Code:  code,
		})
		return
	}

	c.JSON(http.StatusOK, model.CalculateResponse{
		Result:   result,
		Operands: req.Operands,
	})
}

// RegisterOperations mounts per-operation handlers on the given Gin route group.
func RegisterOperations(r *gin.RouterGroup) {
	r.POST("/add", addHandler)
	r.POST("/subtract", subtractHandler)
	r.POST("/multiply", multiplyHandler)
	r.POST("/divide", divideHandler)
	r.POST("/power", powerHandler)
	r.POST("/sqrt", sqrtHandler)
	r.POST("/percentage", percentageHandler)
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
