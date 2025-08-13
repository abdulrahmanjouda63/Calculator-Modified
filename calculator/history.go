package calculator

import "fmt"

var History []Calculation

func AddToHistory(calc Calculation) {
    History = append(History, calc)
}

func ShowHistory() {
    if len(History) == 0 {
        fmt.Println("History is empty.")
        return
    }
    fmt.Println("\n-- Calculation History ----")
    for i, calc := range History {
        fmt.Printf("%d. %.2f %s %.2f = %.2f\n", i+1, calc.Number1, calc.Operator, calc.Number2, calc.Result)
    }
}

func ClearHistory() {
    History = nil
    fmt.Println("History Cleared")
}
