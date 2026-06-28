// Package service provides pure calculator functions for arithmetic operations.
package service

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrDivisionByZero = errors.New("division by zero")
	ErrNegativeSqrt   = errors.New("square root of negative number")
	ErrOverflow       = errors.New("overflow: result exceeds maximum value")
)

// RoundToPrecision rounds a float64 to the given number of decimal places.
func RoundToPrecision(val float64, prec int) float64 {
	if prec == 0 {
		return math.Round(val)
	}
	pow := math.Pow(10, float64(prec))
	rounded := math.Round(val*pow) / pow
	if math.IsInf(rounded, 0) {
		return val // return unrounded if rounding caused overflow
	}
	return rounded
}

// Add returns the sum of a and b rounded to the given precision.
func Add(a, b float64, precision int) (float64, error) {
	result := a + b
	if math.IsInf(result, 0) {
		return 0, ErrOverflow
	}
	return RoundToPrecision(result, precision), nil
}

// Subtract returns a minus b rounded to the given precision.
func Subtract(a, b float64, precision int) (float64, error) {
	result := a - b
	if math.IsInf(result, 0) {
		return 0, ErrOverflow
	}
	return RoundToPrecision(result, precision), nil
}

// Multiply returns the product of a and b rounded to the given precision.
func Multiply(a, b float64, precision int) (float64, error) {
	result := a * b
	if math.IsInf(result, 0) {
		return 0, ErrOverflow
	}
	return RoundToPrecision(result, precision), nil
}

// Divide returns a divided by b rounded to the given precision.
func Divide(a, b float64, precision int) (float64, error) {
	if b == 0 {
		return 0, ErrDivisionByZero
	}
	result := a / b
	if math.IsInf(result, 0) {
		return 0, errors.New("overflow: result exceeds maximum value")
	}
	return RoundToPrecision(result, precision), nil
}

// Power returns a raised to the power of b rounded to the given precision.
func Power(a, b float64, precision int) (float64, error) {
	result := math.Pow(a, b)
	if math.IsInf(result, 0) {
		return 0, ErrOverflow
	}
	return RoundToPrecision(result, precision), nil
}

// Sqrt returns the square root of a rounded to the given precision.
func Sqrt(a float64, precision int) (float64, error) {
	if a < 0 {
		return 0, fmt.Errorf("%w: %v", ErrNegativeSqrt, a)
	}
	result := math.Sqrt(a)
	return RoundToPrecision(result, precision), nil
}

// Percentage returns b% of a, rounded to the given precision.
// For example, Percentage(50, 20) = 10 (20% of 50).
func Percentage(a, b float64, precision int) (float64, error) {
	result := a * b / 100
	if math.IsInf(result, 0) {
		return 0, ErrOverflow
	}
	return RoundToPrecision(result, precision), nil
}

// Execute dispatches to the appropriate operation based on the operation name.
func Execute(operation string, operands []float64, precision int) (float64, error) {
	switch operation {
	case "add":
		return Add(operands[0], operands[1], precision)
	case "subtract":
		return Subtract(operands[0], operands[1], precision)
	case "multiply":
		return Multiply(operands[0], operands[1], precision)
	case "divide":
		return Divide(operands[0], operands[1], precision)
	case "power":
		return Power(operands[0], operands[1], precision)
	case "sqrt":
		return Sqrt(operands[0], precision)
	case "percentage":
		return Percentage(operands[0], operands[1], precision)
	default:
		return 0, fmt.Errorf("unknown operation: %s", operation)
	}
}
