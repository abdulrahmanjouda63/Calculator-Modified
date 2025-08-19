package calculator

import (
    "LV3/registry"
    "errors"
    "testing"
)

func TestCalculator_Evaluate(t *testing.T) {
    registry := registry.NewOperationRegistry()
    calc := NewCalculator(registry)

    tests := []struct {
        name     string
        expr     string
        expected float64
        err      error
    }{
        {
            name:     "Simple addition",
            expr:     "2 + 3",
            expected: 5.0,
            err:      nil,
        },
        {
            name:     "Multiplication precedence",
            expr:     "2 + 3 * 4",
            expected: 14.0,
            err:      nil,
        },
        {
            name:     "Division by zero",
            expr:     "10 / 0",
            expected: 0.0,
            err:      errors.New("cannot divide by zero"),
        },
        {
            name:     "Empty expression",
            expr:     "",
            expected: 0.0,
            err:      errors.New("empty expression"),
        },
        {
            name:     "Invalid token",
            expr:     "2 + a",
            expected: 0.0,
            err:      errors.New("invalid token: a"),
        },
        {
            name:     "Invalid expression",
            expr:     "2 +",
            expected: 0.0,
            err:      errors.New("invalid expression"),
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := calc.Evaluate(tt.expr)
            if err != nil && tt.err == nil {
                t.Errorf("Evaluate(%q) unexpected error: %v", tt.expr, err)
                return
            }
            if err == nil && tt.err != nil {
                t.Errorf("Evaluate(%q) expected error: %v, got none", tt.expr, tt.err)
                return
            }
            if err != nil && tt.err != nil && err.Error() != tt.err.Error() {
                t.Errorf("Evaluate(%q) expected error: %v, got: %v", tt.expr, tt.err, err)
                return
            }
            if result != tt.expected {
                t.Errorf("Evaluate(%q) = %v, want %v", tt.expr, result, tt.expected)
            }
        })
    }
}