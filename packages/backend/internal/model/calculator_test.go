package model

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func TestRequiredOperandCount(t *testing.T) {
	tests := []struct {
		name     string
		op       string
		expected int
	}{
		{"add", OpAdd, 2},
		{"subtract", OpSubtract, 2},
		{"multiply", OpMultiply, 2},
		{"divide", OpDivide, 2},
		{"power", OpPower, 2},
		{"sqrt", OpSqrt, 1},
		{"percentage", OpPercentage, 2},
		{"unknown", "unknown", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RequiredOperandCount(tt.op)
			if got != tt.expected {
				t.Errorf("RequiredOperandCount(%q) = %d, want %d", tt.op, got, tt.expected)
			}
		})
	}
}

func TestCalculateRequest_Validate(t *testing.T) {
	tests := []struct {
		name       string
		operation  string
		req        CalculateRequest
		wantErr    bool
		errSub     string
		errCode    string
	}{
		{
			name:      "invalid operation",
			operation: "mod",
			req:       CalculateRequest{Operands: []float64{1, 2}},
			wantErr:   true,
			errSub:    "invalid operation",
			errCode:   ErrInvalidOperation,
		},
		{
			name:      "valid add",
			operation: OpAdd,
			req:       CalculateRequest{Operands: []float64{10, 5}},
			wantErr:   false,
		},
		{
			name:      "valid subtract",
			operation: OpSubtract,
			req:       CalculateRequest{Operands: []float64{10, 5}},
			wantErr:   false,
		},
		{
			name:      "valid multiply",
			operation: OpMultiply,
			req:       CalculateRequest{Operands: []float64{10, 5}},
			wantErr:   false,
		},
		{
			name:      "valid divide",
			operation: OpDivide,
			req:       CalculateRequest{Operands: []float64{10, 5}},
			wantErr:   false,
		},
		{
			name:      "valid power",
			operation: OpPower,
			req:       CalculateRequest{Operands: []float64{2, 10}},
			wantErr:   false,
		},
		{
			name:      "valid sqrt",
			operation: OpSqrt,
			req:       CalculateRequest{Operands: []float64{144}},
			wantErr:   false,
		},
		{
			name:      "valid percentage",
			operation: OpPercentage,
			req:       CalculateRequest{Operands: []float64{50, 20}},
			wantErr:   false,
		},
		{
			name:      "add with wrong operand count (1)",
			operation: OpAdd,
			req:       CalculateRequest{Operands: []float64{10}},
			wantErr:   true,
			errSub:    "requires 2 operand",
			errCode:   ErrWrongOperandCount,
		},
		{
			name:      "add with wrong operand count (3)",
			operation: OpAdd,
			req:       CalculateRequest{Operands: []float64{10, 5, 1}},
			wantErr:   true,
			errSub:    "requires 2 operand",
			errCode:   ErrWrongOperandCount,
		},
		{
			name:      "sqrt with wrong operand count (2)",
			operation: OpSqrt,
			req:       CalculateRequest{Operands: []float64{144, 0}},
			wantErr:   true,
			errSub:    "requires 1 operand",
			errCode:   ErrWrongOperandCount,
		},
		{
			name:      "sqrt with no operands",
			operation: OpSqrt,
			req:       CalculateRequest{Operands: []float64{}},
			wantErr:   true,
			errSub:    "requires 1 operand",
			errCode:   ErrWrongOperandCount,
		},
		{
			name:      "negative precision",
			operation: OpAdd,
			req:       CalculateRequest{Operands: []float64{10, 5}, Precision: ptrInt(-1)},
			wantErr:   true,
			errSub:    "non-negative",
			errCode:   ErrInvalidPrecision,
		},
		{
			name:      "precision exceeds maximum",
			operation: OpAdd,
			req:       CalculateRequest{Operands: []float64{10, 5}, Precision: ptrInt(20)},
			wantErr:   true,
			errSub:    "exceed",
			errCode:   ErrInvalidPrecision,
		},
		{
			name:      "zero precision",
			operation: OpAdd,
			req:       CalculateRequest{Operands: []float64{10, 5}, Precision: ptrInt(0)},
			wantErr:   false,
		},
		{
			name:      "positive precision",
			operation: OpAdd,
			req:       CalculateRequest{Operands: []float64{10, 5}, Precision: ptrInt(4)},
			wantErr:   false,
		},
		{
			name:      "nil precision defaults",
			operation: OpAdd,
			req:       CalculateRequest{Operands: []float64{10, 5}, Precision: nil},
			wantErr:   false,
		},
		{
			name:      "NaN operand",
			operation: OpAdd,
			req:       CalculateRequest{Operands: []float64{10, math.NaN()}},
			wantErr:   true,
			errSub:    "not a valid number",
			errCode:   ErrInvalidOperand,
		},
		{
			name:      "Inf operand positive",
			operation: OpAdd,
			req:       CalculateRequest{Operands: []float64{10, math.Inf(1)}},
			wantErr:   true,
			errSub:    "not a valid number",
			errCode:   ErrInvalidOperand,
		},
		{
			name:      "Inf operand negative",
			operation: OpAdd,
			req:       CalculateRequest{Operands: []float64{math.Inf(-1), 5}},
			wantErr:   true,
			errSub:    "not a valid number",
			errCode:   ErrInvalidOperand,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate(tt.operation)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error containing %q, got nil", tt.errSub)
					return
				}
				if !strings.Contains(err.Error(), tt.errSub) {
					t.Errorf("Validate() error = %q, want to contain %q", err.Error(), tt.errSub)
				}
				if tt.errCode != "" {
					var validationErr *ValidationError
					if !errors.As(err, &validationErr) {
						t.Errorf("Validate() error should be a *ValidationError, got %T", err)
					} else if validationErr.Code != tt.errCode {
						t.Errorf("ValidationError.Code = %q, want %q", validationErr.Code, tt.errCode)
					}
				}
			} else {
				if err != nil {
					t.Errorf("Validate() unexpected error = %v", err)
				}
			}
		})
	}
}

func TestCalculateRequest_DefaultPrecision(t *testing.T) {
	req := CalculateRequest{Operands: []float64{10, 5}, Precision: nil}
	err := req.Validate(OpAdd)
	if err != nil {
		t.Fatalf("Validate() unexpected error = %v", err)
	}

	precision := req.DefaultPrecision()
	if precision != 2 {
		t.Errorf("DefaultPrecision() = %d, want 2", precision)
	}
}

func TestCalculateRequest_PrecisionWithDefault(t *testing.T) {
	req := CalculateRequest{Operands: []float64{10, 5}, Precision: ptrInt(4)}
	err := req.Validate(OpAdd)
	if err != nil {
		t.Fatalf("Validate() unexpected error = %v", err)
	}

	precision := req.DefaultPrecision()
	if precision != 4 {
		t.Errorf("DefaultPrecision() = %d, want 4", precision)
	}
}

func ptrInt(i int) *int {
	return &i
}
