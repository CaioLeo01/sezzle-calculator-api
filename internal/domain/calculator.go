package domain

import (
	"errors"
	"fmt"
	"math"
	"time"
)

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
	ErrInvalidOperation = errors.New("invalid operation")
	ErrInvalidArity     = errors.New("invalid operand count")
	ErrDivisionByZero   = errors.New("division by zero")
	ErrNegativeRoot     = errors.New("square root of a negative value")
	ErrInvalidExponent  = errors.New("power is outside the real domain")
	ErrNonFinite        = errors.New("calculation result is not finite")
)

type Calculation struct {
	ID        int64     `json:"id"`
	Operation Operation `json:"operation"`
	Operands  []float64 `json:"operands"`
	Result    float64   `json:"result"`
	CreatedAt time.Time `json:"createdAt"`
}

func Arity(operation Operation) (int, bool) {
	switch operation {
	case SquareRoot:
		return 1, true
	case Add, Subtract, Multiply, Divide, Power, Percentage:
		return 2, true
	default:
		return 0, false
	}
}

func Evaluate(operation Operation, operands []float64) (float64, error) {
	want, ok := Arity(operation)
	if !ok {
		return 0, fmt.Errorf("%w: %q", ErrInvalidOperation, operation)
	}
	if len(operands) != want {
		return 0, fmt.Errorf("%w: %s requires %d", ErrInvalidArity, operation, want)
	}
	for _, operand := range operands {
		if math.IsNaN(operand) || math.IsInf(operand, 0) {
			return 0, ErrNonFinite
		}
	}

	var result float64
	switch operation {
	case Add:
		result = operands[0] + operands[1]
	case Subtract:
		result = operands[0] - operands[1]
	case Multiply:
		result = operands[0] * operands[1]
	case Divide:
		if operands[1] == 0 {
			return 0, ErrDivisionByZero
		}
		result = operands[0] / operands[1]
	case Power:
		result = math.Pow(operands[0], operands[1])
		if math.IsNaN(result) || (operands[0] == 0 && operands[1] < 0) {
			return 0, ErrInvalidExponent
		}
	case SquareRoot:
		if operands[0] < 0 {
			return 0, ErrNegativeRoot
		}
		result = math.Sqrt(operands[0])
	case Percentage:
		result = operands[0] * (operands[1] / 100)
	}
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return 0, ErrNonFinite
	}
	return result, nil
}
