package main

import(
	"LV3/calculator"
    "LV3/history"
    "LV3/registry"
    "LV3/ui"
)
func main() {
	registry := registry.NewOperationRegistry()
    calc := calculator.NewCalculator(registry)
    history := history.NewHistoryManager()
    ui := ui.NewUserInterface(calc, history)
    ui.Run()
}