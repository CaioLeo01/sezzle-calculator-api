package domain

import (
	"errors"
	"math"
	"testing"
)

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name      string
		operation Operation
		operands  []float64
		want      float64
	}{
		{"add", Add, []float64{2, 3}, 5},
		{"decimal add", Add, []float64{0.1, 0.2}, 0.30000000000000004},
		{"subtract", Subtract, []float64{2, 3}, -1},
		{"multiply", Multiply, []float64{-2, 3}, -6},
		{"divide", Divide, []float64{7.5, 2.5}, 3},
		{"power", Power, []float64{2, 3}, 8},
		{"negative base integer power", Power, []float64{-2, 3}, -8},
		{"sqrt", SquareRoot, []float64{9}, 3},
		{"sqrt zero", SquareRoot, []float64{0}, 0},
		{"percentage", Percentage, []float64{200, 15}, 30},
		{"percentage of negative value", Percentage, []float64{-200, 15}, -30},
		{"zero exponent", Power, []float64{0, 0}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Evaluate(tt.operation, tt.operands)
			if err != nil {
				t.Fatalf("Evaluate() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("Evaluate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEvaluateRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name      string
		operation Operation
		operands  []float64
		wantErr   error
	}{
		{"unknown operation", Operation("unknown"), []float64{1, 2}, ErrInvalidOperation},
		{"too few operands", Add, []float64{1}, ErrInvalidArity},
		{"too many operands", SquareRoot, []float64{1, 2}, ErrInvalidArity},
		{"divide by zero", Divide, []float64{1, 0}, ErrDivisionByZero},
		{"negative root", SquareRoot, []float64{-1}, ErrNegativeRoot},
		{"negative base fractional power", Power, []float64{-2, 0.5}, ErrInvalidExponent},
		{"zero negative power", Power, []float64{0, -1}, ErrInvalidExponent},
		{"infinite operand", Add, []float64{math.Inf(1), 1}, ErrNonFinite},
		{"nan operand", Add, []float64{math.NaN(), 1}, ErrNonFinite},
		{"overflow", Multiply, []float64{math.MaxFloat64, 2}, ErrNonFinite},
		{"overflow percentage", Percentage, []float64{math.MaxFloat64, 200}, ErrNonFinite},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Evaluate(tt.operation, tt.operands)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Evaluate() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestArity(t *testing.T) {
	if got, ok := Arity(SquareRoot); !ok || got != 1 {
		t.Fatalf("Arity(sqrt) = %d, %v; want 1, true", got, ok)
	}
	for _, op := range []Operation{Add, Subtract, Multiply, Divide, Power, Percentage} {
		if got, ok := Arity(op); !ok || got != 2 {
			t.Errorf("Arity(%s) = %d, %v; want 2, true", op, got, ok)
		}
	}
	if _, ok := Arity(Operation("unknown")); ok {
		t.Fatal("Arity(unknown) should be unsupported")
	}
}
