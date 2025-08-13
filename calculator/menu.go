package calculator

import (
    "bufio"
    "fmt"
    "strings"
)

func StartMenu(reader *bufio.Reader) {
    for {
        fmt.Println("\n--- Enhanced Calculator ---")
        fmt.Println("1. Perform Calculation")
        fmt.Println("2. View History")
        fmt.Println("3. Clear History")
        fmt.Println("4. Exit")
        fmt.Print("Select an option (1-4): ")

        input, _ := reader.ReadString('\n')
        input = strings.TrimSpace(input)

        switch input {
        case "1":
            number1, ok := ReadNumber("Enter First Number: ", reader)
            if !ok {
                continue
            }

            operator := ReadOperator("Enter Operator (+, -, *, /): ", reader)

            number2, ok := ReadNumber("Enter Second Number: ", reader)
            if !ok {
                continue
            }

            var result float64
            var err error

            switch operator {
            case "+":
                result = Add(number1, number2)
            case "-":
                result = Subtract(number1, number2)
            case "*":
                result = Multiply(number1, number2)
            case "/":
                result, err = Divide(number1, number2)
                if err != nil {
                    fmt.Println("Error:", err)
                    continue
                }
            default:
                fmt.Println("Invalid Operator")
                continue
            }

            calc := Calculation{
                Number1:  number1,
                Operator: operator,
                Number2:  number2,
                Result:   result,
            }
            AddToHistory(calc)
            fmt.Printf("Result: %.2f\n", result)

        case "2":
            ShowHistory()

        case "3":
            ClearHistory()

        case "4":
            fmt.Println("Goodbye")
            return

        default:
            fmt.Println("Invalid Selection")
        }
    }
}
