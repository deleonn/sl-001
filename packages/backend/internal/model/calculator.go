package model

import (
	"fmt"
	"math"
	"strings"
)

// ValidationError codes.
const (
	ErrInvalidOperation   = "INVALID_OPERATION"
	ErrWrongOperandCount  = "WRONG_OPERAND_COUNT"
	ErrInvalidPrecision   = "INVALID_PRECISION"
	ErrInvalidOperand     = "INVALID_OPERAND"
)

// ValidationError represents a typed validation error from request validation.
type ValidationError struct {
	Code    string
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

// Is implements error comparison for errors.Is.
func (e *ValidationError) Is(target error) bool {
	t, ok := target.(*ValidationError)
	if !ok {
		return false
	}
	return e.Code == t.Code
}

// Operation constants.
const (
	OpAdd        = "add"
	OpSubtract   = "subtract"
	OpMultiply   = "multiply"
	OpDivide     = "divide"
	OpPower      = "power"
	OpSqrt       = "sqrt"
	OpPercentage = "percentage"
)

var validOperations = map[string]bool{
	OpAdd:        true,
	OpSubtract:   true,
	OpMultiply:   true,
	OpDivide:     true,
	OpPower:      true,
	OpSqrt:       true,
	OpPercentage: true,
}

// RequiredOperandCount returns the number of operands required for a given operation.
func RequiredOperandCount(operation string) int {
	switch operation {
	case OpAdd, OpSubtract, OpMultiply, OpDivide, OpPower, OpPercentage:
		return 2
	case OpSqrt:
		return 1
	default:
		return 0
	}
}

// operationalList returns a sorted list of all valid operation names.
func operationalList() []string {
	list := make([]string, 0, len(validOperations))
	for op := range validOperations {
		list = append(list, op)
	}
	return list
}

// CalculateRequest represents a calculation request from the client.
type CalculateRequest struct {
	Operation string    `json:"operation" binding:"required"`
	Operands  []float64 `json:"operands" binding:"required,min=1"`
	Precision *int      `json:"precision,omitempty"`
}

// Validate checks the request for business-level validation beyond struct tags.
func (r *CalculateRequest) Validate() error {
	if r.Operation == "" {
		return &ValidationError{Code: ErrInvalidOperation, Message: "operation is required"}
	}

	if !validOperations[r.Operation] {
		return &ValidationError{
			Code:    ErrInvalidOperation,
			Message: fmt.Sprintf("invalid operation: %q. must be one of: %s", r.Operation, strings.Join(operationalList(), ", ")),
		}
	}

	required := RequiredOperandCount(r.Operation)
	if len(r.Operands) != required {
		return &ValidationError{
			Code:    ErrWrongOperandCount,
			Message: fmt.Sprintf("operation %q requires %d operand(s), got %d", r.Operation, required, len(r.Operands)),
		}
	}

	if r.Precision != nil && *r.Precision < 0 {
		return &ValidationError{Code: ErrInvalidPrecision, Message: "precision must be non-negative"}
	}

	if r.Precision != nil && *r.Precision > 15 {
		return &ValidationError{Code: ErrInvalidPrecision, Message: "precision must not exceed 15"}
	}

	for _, v := range r.Operands {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return &ValidationError{
				Code:    ErrInvalidOperand,
				Message: fmt.Sprintf("operand %v is not a valid number", v),
			}
		}
	}

	return nil
}

// DefaultPrecision returns the precision value, defaulting to 2 if nil.
func (r *CalculateRequest) DefaultPrecision() int {
	if r.Precision == nil {
		return 2
	}
	return *r.Precision
}

// CalculateResponse is returned on successful calculation.
type CalculateResponse struct {
	Result    float64   `json:"result"`
	Operation string    `json:"operation"`
	Operands  []float64 `json:"operands"`
}

// ErrorResponse is returned when a calculation fails.
type ErrorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}
