package calculator

import (
    "fmt"
)

type Calculation struct {
    Number1  float64
    Operator string
    Number2  float64
    Result   float64
}

func Add(a float64, b float64) float64 {
    return a + b
}

func Subtract(a float64, b float64) float64 {
    return a - b
}

func Multiply(a float64, b float64) float64 {
    return a * b
}

func Divide(a float64, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("cannot divide by zero")
    }
    return a / b, nil
}
