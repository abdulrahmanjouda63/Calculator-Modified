package ui

import (
    "bufio"
    "LV3/calculator"
    "LV3/history"
    "fmt"
    "os"
    "strconv"
    "strings"
)

// UserInterface handles user interaction
type UserInterface struct {
    reader  *bufio.Reader
    calc    *calculator.Calculator
    history *history.HistoryManager
}

func NewUserInterface(calc *calculator.Calculator, history *history.HistoryManager) *UserInterface {
    return &UserInterface{
        reader:  bufio.NewReader(os.Stdin),
        calc:    calc,
        history: history,
    }
}

func (ui *UserInterface) Run() {
    for {
        fmt.Println("\n--- Advanced Calculator ---")
        fmt.Println("1. Enter Expression")
        fmt.Println("2. View History")
        fmt.Println("3. Re-run Previous Expression")
        fmt.Println("4. Exit")
        fmt.Print("Select an option (1-4): ")

        choice, _ := ui.reader.ReadString('\n')
        choice = strings.TrimSpace(choice)

        switch choice {
        case "1":
            ui.handleNewExpression()
        case "2":
            ui.handleViewHistory()
        case "3":
            ui.handleRerunExpression()
        case "4":
            fmt.Println("Goodbye!")
            return
        default:
            fmt.Println("Invalid option. Please enter 1-4.")
        }
    }
}

func (ui *UserInterface) handleNewExpression() {
    fmt.Print("Enter expression (e.g., 2 + 3 * 4): ")
    input, _ := ui.reader.ReadString('\n')
    input = strings.TrimSpace(input)

    result, err := ui.calc.Evaluate(input)
    if err != nil {
        fmt.Println("Error:", err)
        return
    }

    ui.history.Add(input, result)
    fmt.Printf("Result: %.2f\n", result)
}

func (ui *UserInterface) handleViewHistory() {
    history := ui.history.GetAll()
    if len(history) == 0 {
        fmt.Println("History is empty.")
        return
    }
    fmt.Println("\n--- Expression History ---")
    for i, record := range history {
        fmt.Printf("%d. %s = %.2f\n", i+1, record.Expression, record.Result)
    }
}

func (ui *UserInterface) handleRerunExpression() {
    history := ui.history.GetAll()
    if len(history) == 0 {
        fmt.Println("No expressions to rerun.")
        return
    }
    fmt.Printf("Select expression index (1 to %d): ", len(history))
    indexInput, _ := ui.reader.ReadString('\n')
    indexInput = strings.TrimSpace(indexInput)
    index, err := strconv.Atoi(indexInput)
    if err != nil {
        fmt.Println("Invalid index.")
        return
    }

    record, err := ui.history.Get(index)
    if err != nil {
        fmt.Println("Error:", err)
        return
    }

    result, err := ui.calc.Evaluate(record.Expression)
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    ui.history.Add(record.Expression, result)
    fmt.Printf("Re-evaluated: %s = %.2f\n", record.Expression, result)
}