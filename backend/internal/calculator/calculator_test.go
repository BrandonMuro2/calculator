package calculator

import (
	"errors"
	"math"
	"testing"
)

func floatPointer(value float64) *float64 {
	return &value
}

func TestCalculate(t *testing.T) {
	tests := []struct {
		name      string
		operation Operation
		operandA  float64
		operandB  *float64
		want      float64
	}{
		{name: "addition", operation: Add, operandA: 8, operandB: floatPointer(2), want: 10},
		{name: "subtraction", operation: Subtract, operandA: 8, operandB: floatPointer(2), want: 6},
		{name: "multiplication", operation: Multiply, operandA: 8, operandB: floatPointer(2), want: 16},
		{name: "division", operation: Divide, operandA: 8, operandB: floatPointer(2), want: 4},
		{name: "power", operation: Power, operandA: 2, operandB: floatPointer(3), want: 8},
		{name: "square root", operation: SquareRoot, operandA: 81, want: 9},
		{name: "percentage", operation: Percentage, operandA: 20, operandB: floatPointer(50), want: 10},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Calculate(test.operation, test.operandA, test.operandB)
			if err != nil {
				t.Fatalf("Calculate() unexpected error: %v", err)
			}
			if math.Abs(got-test.want) > 1e-12 {
				t.Fatalf("Calculate() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestCalculateErrors(t *testing.T) {
	tests := []struct {
		name      string
		operation Operation
		operandA  float64
		operandB  *float64
		wantError error
	}{
		{name: "division by zero", operation: Divide, operandA: 4, operandB: floatPointer(0), wantError: ErrDivisionByZero},
		{name: "negative square root", operation: SquareRoot, operandA: -1, wantError: ErrNegativeRoot},
		{name: "missing second operand", operation: Add, operandA: 1, wantError: ErrMissingOperand},
		{name: "unknown operation", operation: Operation("modulo"), operandA: 1, operandB: floatPointer(2), wantError: ErrUnknownOperation},
		{name: "non-finite result", operation: Power, operandA: math.MaxFloat64, operandB: floatPointer(2), wantError: ErrNonFiniteResult},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Calculate(test.operation, test.operandA, test.operandB)
			if !errors.Is(err, test.wantError) {
				t.Fatalf("Calculate() error = %v, want %v", err, test.wantError)
			}
		})
	}
}
