package calculator

import (
    "bufio"
    "fmt"
    "strconv"
    "strings"
)

func ReadNumber(prompt string, reader *bufio.Reader) (float64, bool) {
    fmt.Print(prompt)
    input, _ := reader.ReadString('\n')
    input = strings.TrimSpace(input)
    number, err := strconv.ParseFloat(input, 64)
    if err != nil {
        fmt.Println("Invalid Number")
        return 0, false
    }
    return number, true
}

func ReadOperator(prompt string, reader *bufio.Reader) string {
    fmt.Print(prompt)
    operator, _ := reader.ReadString('\n')
    return strings.TrimSpace(operator)
}
