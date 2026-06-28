package model

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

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
		return errors.New("operation is required")
	}

	if !validOperations[r.Operation] {
		return fmt.Errorf("invalid operation: %q. must be one of: %s", r.Operation, strings.Join(operationalList(), ", "))
	}

	required := RequiredOperandCount(r.Operation)
	if len(r.Operands) != required {
		return fmt.Errorf("operation %q requires %d operand(s), got %d", r.Operation, required, len(r.Operands))
	}

	if r.Precision != nil && *r.Precision < 0 {
		return errors.New("precision must be non-negative")
	}

	for _, v := range r.Operands {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("operand %v is not a valid number", v)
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
