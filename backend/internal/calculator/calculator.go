package calculator

import (
	"errors"
	"math"
)

// Operation identifies a supported calculator operation.
type Operation string

const (
	Add        Operation = "add"
	Subtract   Operation = "subtract"
	Multiply   Operation = "multiply"
	Divide     Operation = "divide"
	Power      Operation = "power"
	SquareRoot Operation = "sqrt"
	Percentage Operation = "percentage"
)

var (
	ErrUnknownOperation = errors.New("unsupported operation")
	ErrMissingOperand   = errors.New("operandB is required for this operation")
	ErrDivisionByZero   = errors.New("cannot divide by zero")
	ErrNegativeRoot     = errors.New("cannot calculate the square root of a negative number")
	ErrNonFiniteResult  = errors.New("calculation produced a non-finite result")
)

// Calculate evaluates an operation. operandB may be omitted only for square root.
func Calculate(operation Operation, operandA float64, operandB *float64) (float64, error) {
	var result float64

	switch operation {
	case SquareRoot:
		if operandA < 0 {
			return 0, ErrNegativeRoot
		}
		result = math.Sqrt(operandA)
	case Add, Subtract, Multiply, Divide, Power, Percentage:
		if operandB == nil {
			return 0, ErrMissingOperand
		}

		switch operation {
		case Add:
			result = operandA + *operandB
		case Subtract:
			result = operandA - *operandB
		case Multiply:
			result = operandA * *operandB
		case Divide:
			if *operandB == 0 {
				return 0, ErrDivisionByZero
			}
			result = operandA / *operandB
		case Power:
			result = math.Pow(operandA, *operandB)
		case Percentage:
			result = (operandA / 100) * *operandB
		}
	default:
		return 0, ErrUnknownOperation
	}

	if math.IsInf(result, 0) || math.IsNaN(result) {
		return 0, ErrNonFiniteResult
	}

	return result, nil
}
