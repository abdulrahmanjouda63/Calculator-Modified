package calculator

import (
    "LV3/registry"
    "LV3/utils"
    "errors"
    "fmt"
    "strings"
)

// Calculator evaluates mathematical expressions
type Calculator struct {
    registry *registry.OperationRegistry
}

func NewCalculator(registry *registry.OperationRegistry) *Calculator {
    return &Calculator{registry: registry}
}

func (c *Calculator) Evaluate(expr string) (float64, error) {
    tokens := strings.Fields(expr)
    if len(tokens) == 0 {
        return 0, errors.New("empty expression")
    }

    var numStack []float64
    var opStack []string

    for _, token := range tokens {
        if utils.IsNumber(token) {
            num, _ := utils.ParseNumber(token)
            numStack = append(numStack, num)
        } else if op, exists := c.registry.GetOperation(token); exists {
            for len(opStack) > 0 {
                topOp, _ := c.registry.GetOperation(opStack[len(opStack)-1])
                if topOp.Precedence() >= op.Precedence() {
                    if err := c.applyTopOperator(&numStack, &opStack); err != nil {
                        return 0, err
                    }
                } else {
                    break
                }
            }
            opStack = append(opStack, token)
        } else {
            return 0, fmt.Errorf("invalid token: %s", token)
        }
    }

    for len(opStack) > 0 {
        if err := c.applyTopOperator(&numStack, &opStack); err != nil {
            return 0, err
        }
    }

    if len(numStack) != 1 {
        return 0, errors.New("invalid expression")
    }

    return numStack[0], nil
}

func (c *Calculator) applyTopOperator(numStack *[]float64, opStack *[]string) error {
    if len(*numStack) < 2 {
        return errors.New("not enough operands")
    }

    b := (*numStack)[len(*numStack)-1]
    a := (*numStack)[len(*numStack)-2]
    *numStack = (*numStack)[:len(*numStack)-2]

    opSymbol := (*opStack)[len(*opStack)-1]
    *opStack = (*opStack)[:len(*opStack)-1]

    op, _ := c.registry.GetOperation(opSymbol)
    result, err := op.Apply(a, b)
    if err != nil {
        return err
    }

    *numStack = append(*numStack, result)
    return nil
}