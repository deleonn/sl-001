package service

import (
	"math"
	"testing"
)

func TestAdd(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		want     float64
		precision int
	}{
		{"positive", 10, 5, 15, 2},
		{"negative", -10, -5, -15, 2},
		{"zero", 0, 0, 0, 2},
		{"floats", 1.5, 2.3, 3.8, 1},
		{"large", 1e10, 1e10, 2e10, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Add(tt.a, tt.b, tt.precision)
			if err != nil {
				t.Fatalf("Add(%v, %v) returned unexpected error: %v", tt.a, tt.b, err)
			}
			if got != tt.want {
				t.Errorf("Add(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestSubtract(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		want     float64
		precision int
	}{
		{"positive", 10, 5, 5, 2},
		{"negative result", 5, 10, -5, 2},
		{"zero", 10, 10, 0, 2},
		{"floats", 3.14, 1.14, 2, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Subtract(tt.a, tt.b, tt.precision)
			if err != nil {
				t.Fatalf("Subtract(%v, %v) returned unexpected error: %v", tt.a, tt.b, err)
			}
			if got != tt.want {
				t.Errorf("Subtract(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestMultiply(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		want     float64
		precision int
	}{
		{"positive", 10, 5, 50, 2},
		{"negative", -10, 5, -50, 2},
		{"zero", 10, 0, 0, 2},
		{"floats", 0.1, 0.2, 0.02, 2},
		{"large", 1e8, 1e8, 1e16, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Multiply(tt.a, tt.b, tt.precision)
			if err != nil {
				t.Fatalf("Multiply(%v, %v) returned unexpected error: %v", tt.a, tt.b, err)
			}
			if got != tt.want {
				t.Errorf("Multiply(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestDivide(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		want     float64
		precision int
	}{
		{"even", 10, 5, 2, 2},
		{"negative", -10, 5, -2, 2},
		{"floats", 1, 3, 0.3333, 4},
		{"zero numerator", 0, 5, 0, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Divide(tt.a, tt.b, tt.precision)
			if err != nil {
				t.Fatalf("Divide(%v, %v) returned unexpected error: %v", tt.a, tt.b, err)
			}
			if got != tt.want {
				t.Errorf("Divide(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}

	// Division by zero should error.
	_, err := Divide(10, 0, 2)
	if err == nil {
		t.Error("Divide(10, 0) expected error, got nil")
	}
}

func TestPower(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		want     float64
		precision int
	}{
		{"positive exponent", 2, 10, 1024, 2},
		{"zero exponent", 10, 0, 1, 2},
		{"one exponent", 10, 1, 10, 2},
		{"negative base", -3, 2, 9, 2},
		{"fractional exponent", 9, 0.5, 3, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Power(tt.a, tt.b, tt.precision)
			if err != nil {
				t.Fatalf("Power(%v, %v) returned unexpected error: %v", tt.a, tt.b, err)
			}
			if got != tt.want {
				t.Errorf("Power(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestSqrt(t *testing.T) {
	tests := []struct {
		name     string
		a        float64
		want     float64
		precision int
	}{
		{"perfect square", 144, 12, 2},
		{"zero", 0, 0, 2},
		{"fraction", 0.25, 0.5, 2},
		{"large", 1e6, 1000, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Sqrt(tt.a, 0, tt.precision)
			if err != nil {
				t.Fatalf("Sqrt(%v) returned unexpected error: %v", tt.a, err)
			}
			if got != tt.want {
				t.Errorf("Sqrt(%v) = %v, want %v", tt.a, got, tt.want)
			}
		})
	}

	// Negative sqrt should error.
	_, err := Sqrt(-1, 0, 2)
	if err == nil {
		t.Error("Sqrt(-1) expected error, got nil")
	}
}

func TestPercentage(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		want     float64
		precision int
	}{
		{"basic", 50, 20, 10, 2},
		{"zero percent", 100, 0, 0, 2},
		{"hundred percent", 100, 100, 100, 2},
		{"fractional", 200, 2.5, 5, 2},
		{"negative base", -100, 10, -10, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Percentage(tt.a, tt.b, tt.precision)
			if err != nil {
				t.Fatalf("Percentage(%v, %v) returned unexpected error: %v", tt.a, tt.b, err)
			}
			if got != tt.want {
				t.Errorf("Percentage(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestRoundToPrecision(t *testing.T) {
	tests := []struct {
		name     string
		val      float64
		prec     int
		want     float64
	}{
		{"zero precision", 3.14159, 0, 3},
		{"two decimals", 0.005, 2, 0.01},
		{"four decimals", 1.00005, 4, 1.0001},
		{"negative number", -3.145, 2, -3.15},
		{"already rounded", 5.0, 2, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RoundToPrecision(tt.val, tt.prec)
			if got != tt.want {
				t.Errorf("RoundToPrecision(%v, %d) = %v, want %v", tt.val, tt.prec, got, tt.want)
			}
		})
	}
}

func TestExecute(t *testing.T) {
	tests := []struct {
		name      string
		operation string
		a, b      float64
		precision int
		want      float64
		wantErr   bool
	}{
		{"add", "add", 10, 5, 2, 15, false},
		{"subtract", "subtract", 10, 5, 2, 5, false},
		{"multiply", "multiply", 10, 5, 2, 50, false},
		{"divide", "divide", 10, 5, 2, 2, false},
		{"power", "power", 2, 10, 2, 1024, false},
		{"sqrt", "sqrt", 144, 0, 2, 12, false},
		{"percentage", "percentage", 50, 20, 2, 10, false},
		{"division by zero", "divide", 10, 0, 2, 0, true},
		{"negative sqrt", "sqrt", -1, 0, 2, 0, true},
		{"unknown operation", "mod", 10, 5, 2, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Execute(tt.operation, tt.a, tt.b, tt.precision)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Execute(%q) expected error, got nil", tt.operation)
				}
				return
			}
			if err != nil {
				t.Fatalf("Execute(%q) unexpected error = %v", tt.operation, err)
			}
			if got != tt.want {
				t.Errorf("Execute(%q) = %v, want %v", tt.operation, got, tt.want)
			}
		})
	}
}

// TestExecute_DivisionByZero_ErrorCode verifies the error message for division by zero.
func TestExecute_DivisionByZero_ErrorCode(t *testing.T) {
	_, err := Execute("divide", 10, 0, 2)
	if err == nil {
		t.Fatal("expected error for division by zero")
	}
	wantSub := "division by zero"
	if !contains(err.Error(), wantSub) {
		t.Errorf("error = %q, want to contain %q", err.Error(), wantSub)
	}
}

// TestExecute_NegativeSqrt_ErrorCode verifies the error message for negative sqrt.
func TestExecute_NegativeSqrt_ErrorCode(t *testing.T) {
	_, err := Execute("sqrt", -1, 0, 2)
	if err == nil {
		t.Fatal("expected error for negative sqrt")
	}
	wantSub := "square root of negative"
	if !contains(err.Error(), wantSub) {
		t.Errorf("error = %q, want to contain %q", err.Error(), wantSub)
	}
}

// TestExecute_Overflow handles extreme values.
func TestExecute_Overflow(t *testing.T) {
	_, err := Execute("multiply", 1e308, 1e308, 2)
	if err == nil {
		t.Error("expected overflow error for extreme multiplication")
	}
}

// TestExecute_Precision verifies precision rounding in Execute.
func TestExecute_Precision(t *testing.T) {
	got, err := Execute("divide", 1, 3, 4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 0.3333 {
		t.Errorf("Execute(\"divide\", 1, 3, 4) = %v, want 0.3333", got)
	}
}

// TestSqrt_Zero verifies sqrt(0) = 0.
func TestSqrt_Zero(t *testing.T) {
	got, err := Sqrt(0, 0, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 0 {
		t.Errorf("Sqrt(0) = %v, want 0", got)
	}
}

// TestPower_ZeroExponent verifies x^0 = 1 for any x.
func TestPower_ZeroExponent(t *testing.T) {
	got, err := Power(999, 0, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 1 {
		t.Errorf("Power(999, 0) = %v, want 1", got)
	}
}

// TestRoundToPrecision_Negative tests rounding negative numbers.
func TestRoundToPrecision_Negative(t *testing.T) {
	got := RoundToPrecision(-0.005, 2)
	if got != -0.01 {
		t.Errorf("RoundToPrecision(-0.005, 2) = %v, want -0.01", got)
	}
}

// TestRoundToPrecision_Midpoint tests banker's rounding behavior.
func TestRoundToPrecision_Midpoint(t *testing.T) {
	got := RoundToPrecision(2.5, 0)
	// math.Round uses "round half away from zero"
	want := 3.0
	if got != want {
		t.Errorf("RoundToPrecision(2.5, 0) = %v, want %v", got, want)
	}
}

// TestExecute_SqrtPrecision verifies precision applies to sqrt.
func TestExecute_SqrtPrecision(t *testing.T) {
	got, err := Execute("sqrt", 2, 0, 4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := 1.4142
	if got != expected {
		t.Errorf("Execute(\"sqrt\", 2, 0, 4) = %v, want %v", got, expected)
	}
}

// TestExecute_PercentageZero verifies 0% of any value is 0.
func TestExecute_PercentageZero(t *testing.T) {
	got, err := Execute("percentage", 100, 0, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 0 {
		t.Errorf("Execute(\"percentage\", 100, 0) = %v, want 0", got)
	}
}

// TestAdd_Zero verifies 0 + 0 = 0.
func TestAdd_Zero(t *testing.T) {
	got, err := Add(0, 0, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 0 {
		t.Errorf("Add(0, 0) = %v, want 0", got)
	}
}

// TestSubtract_Zero verifies x - x = 0.
func TestSubtract_Zero(t *testing.T) {
	got, err := Subtract(42, 42, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 0 {
		t.Errorf("Subtract(42, 42) = %v, want 0", got)
	}
}

// TestMultiply_Zero verifies x * 0 = 0.
func TestMultiply_Zero(t *testing.T) {
	got, err := Multiply(42, 0, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 0 {
		t.Errorf("Multiply(42, 0) = %v, want 0", got)
	}
}

// TestDivide_Negative verifies sign handling.
func TestDivide_Negative(t *testing.T) {
	got, err := Divide(-10, 5, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != -2 {
		t.Errorf("Divide(-10, 5) = %v, want -2", got)
	}
}

// TestDivide_ByNegative verifies sign handling.
func TestDivide_ByNegative(t *testing.T) {
	got, err := Divide(10, -5, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != -2 {
		t.Errorf("Divide(10, -5) = %v, want -2", got)
	}
}

// TestAdd_Floats verifies floating point precision handling.
func TestAdd_Floats(t *testing.T) {
	got, err := Add(0.1, 0.2, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 0.3 {
		t.Errorf("Add(0.1, 0.2, 1) = %v, want 0.3", got)
	}
}

// TestSqrt_LargeNumber verifies sqrt of large numbers.
func TestSqrt_LargeNumber(t *testing.T) {
	got, err := Sqrt(1e12, 0, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 1e6 {
		t.Errorf("Sqrt(1e12) = %v, want 1e6", got)
	}
}

// TestPower_NegativeBase verifies (-3)^2 = 9.
func TestPower_NegativeBase(t *testing.T) {
	got, err := Power(-3, 2, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 9 {
		t.Errorf("Power(-3, 2) = %v, want 9", got)
	}
}

// TestPercentage_Negative verifies percentage of negative values.
func TestPercentage_Negative(t *testing.T) {
	got, err := Percentage(-100, 10, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != -10 {
		t.Errorf("Percentage(-100, 10) = %v, want -10", got)
	}
}

// TestExecute_MultiplyOverflow verifies overflow detection.
func TestExecute_MultiplyOverflow(t *testing.T) {
	_, err := Execute("multiply", math.MaxFloat64, 2, 2)
	if err == nil {
		t.Error("expected overflow error")
	}
}

// TestExecute_DivideBySmall verifies large result from dividing by tiny number.
func TestExecute_DivideBySmall(t *testing.T) {
	got, err := Execute("divide", 1, 1e-308, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 1e308 {
		t.Errorf("Execute(\"divide\", 1, 1e-308) = %v, want 1e308", got)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && indexOf(s, substr) >= 0
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
