package registry

import "errors"

// OperationRegistry manages available operations
type OperationRegistry struct {
    operations map[string]Operation
}

func NewOperationRegistry() *OperationRegistry {
    return &OperationRegistry{
        operations: map[string]Operation{
            "+": &Operator{"+", 1, func(a, b float64) (float64, error) { return a + b, nil }},
            "-": &Operator{"-", 1, func(a, b float64) (float64, error) { return a - b, nil }},
            "*": &Operator{"*", 2, func(a, b float64) (float64, error) { return a * b, nil }},
            "/": &Operator{"/", 2, func(a, b float64) (float64, error) {
                if b == 0 {
                    return 0, errors.New("cannot divide by zero")
                }
                return a / b, nil
            }},
        },
    }
}

func (r *OperationRegistry) AddOperation(symbol string, op Operation) {
    r.operations[symbol] = op
}

func (r *OperationRegistry) GetOperation(symbol string) (Operation, bool) {
    op, exists := r.operations[symbol]
    return op, exists
}