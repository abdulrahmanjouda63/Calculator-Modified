package main

import (
    "bufio"
    "os"

    "calculator_modified/calculator"
)

func main() {
    reader := bufio.NewReader(os.Stdin)
    calculator.StartMenu(reader)
}
