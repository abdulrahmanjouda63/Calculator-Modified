package registry

import (
    "testing"
)

func TestOperationRegistry(t *testing.T) {
    registry := NewOperationRegistry()

    t.Run("Get existing operation", func(t *testing.T) {
        op, exists := registry.GetOperation("+")
        if !exists {
            t.Error("GetOperation('+') expected to exist")
        }
        result, err := op.Apply(2.0, 3.0)
        if err != nil {
            t.Errorf("Apply(2, 3) unexpected error: %v", err)
        }
        if result != 5.0 {
            t.Errorf("Apply(2, 3) = %v, want 5.0", result)
        }
        if op.Precedence() != 1 {
            t.Errorf("Precedence() = %v, want 1", op.Precedence())
        }
    })

    t.Run("Get non-existing operation", func(t *testing.T) {
        _, exists := registry.GetOperation("^")
        if exists {
            t.Error("GetOperation('^') expected to not exist")
        }
    })

    t.Run("Add and get new operation", func(t *testing.T) {
        registry.AddOperation("^", &Operator{
            symbol:     "^",
            precedence: 3,
            operation: func(a, b float64) (float64, error) {
                return a * a, nil // Simplified for testing
            },
        })
        op, exists := registry.GetOperation("^")
        if !exists {
            t.Error("GetOperation('^') expected to exist after adding")
        }
        result, err := op.Apply(2.0, 3.0)
        if err != nil {
            t.Errorf("Apply(2, 3) unexpected error: %v", err)
        }
        if result != 4.0 { // 2^2 = 4 (simplified)
            t.Errorf("Apply(2, 3) = %v, want 4.0", result)
        }
    })
}