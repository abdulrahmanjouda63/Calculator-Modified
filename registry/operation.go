package registry

// Operation defines the interface for mathematical operations
type Operation interface {
    Apply(a, b float64) (float64, error)
    Precedence() int
}

// Operator implements the Operation interface
type Operator struct {
    symbol     string
    precedence int
    operation  func(a, b float64) (float64, error)
}

func (o *Operator) Apply(a, b float64) (float64, error) {
    return o.operation(a, b)
}

func (o *Operator) Precedence() int {
    return o.precedence
}