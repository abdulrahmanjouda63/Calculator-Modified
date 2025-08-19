package ui

import (
	"LV3/calculator"
	"LV3/history"
	"LV3/registry"
	"bufio"
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)


func TestUserInterface_handleNewExpression(t *testing.T) {
    registry := registry.NewOperationRegistry()
    calc := calculator.NewCalculator(registry)
    history := history.NewHistoryManager()
    ui := &UserInterface{
        reader:  bufio.NewReader(bytes.NewBufferString("2 + 3\n")),
        calc:    calc,
        history: history,
    }

    // Capture output
    old := os.Stdout
    r, w, _ := os.Pipe()
    os.Stdout = w
    defer func() { os.Stdout = old }()

    ui.handleNewExpression()

    w.Close()
    var buf bytes.Buffer
    io.Copy(&buf, r)
    output := buf.String()

    if !strings.Contains(output, "Result: 5.00") {
        t.Errorf("handleNewExpression() output = %q, want contains 'Result: 5.00'", output)
    }

    records := history.GetAll()
    if len(records) != 1 || records[0].Expression != "2 + 3" || records[0].Result != 5.0 {
        t.Errorf("handleNewExpression() history = %v, want [{Expression: '2 + 3', Result: 5.0}]", records)
    }
}

func TestUserInterface_handleViewHistory(t *testing.T) {
    registry := registry.NewOperationRegistry()
    calc := calculator.NewCalculator(registry)
    history := history.NewHistoryManager()
    history.Add("2 + 3", 5.0)
    ui := &UserInterface{
        reader:  bufio.NewReader(bytes.NewBufferString("")),
        calc:    calc,
        history: history,
    }

    // Capture output
    old := os.Stdout
    r, w, _ := os.Pipe()
    os.Stdout = w
    defer func() { os.Stdout = old }()

    ui.handleViewHistory()

    w.Close()
    var buf bytes.Buffer
    io.Copy(&buf, r)
    output := buf.String()

    if !strings.Contains(output, "1. 2 + 3 = 5.00") {
        t.Errorf("handleViewHistory() output = %q, want contains '1. 2 + 3 = 5.00'", output)
    }
}

func TestUserInterface_handleRerunExpression(t *testing.T) {
    registry := registry.NewOperationRegistry()
    calc := calculator.NewCalculator(registry)
    history := history.NewHistoryManager()
    history.Add("2 + 3", 5.0)
    ui := &UserInterface{
        reader:  bufio.NewReader(bytes.NewBufferString("1\n")),
        calc:    calc,
        history: history,
    }

    // Capture output
    old := os.Stdout
    r, w, _ := os.Pipe()
    os.Stdout = w
    defer func() { os.Stdout = old }()

    ui.handleRerunExpression()

    w.Close()
    var buf bytes.Buffer
    io.Copy(&buf, r)
    output := buf.String()

    if !strings.Contains(output, "Re-evaluated: 2 + 3 = 5.00") {
        t.Errorf("handleRerunExpression() output = %q, want contains 'Re-evaluated: 2 + 3 = 5.00'", output)
    }

    records := history.GetAll()
    if len(records) != 2 || records[1].Expression != "2 + 3" || records[1].Result != 5.0 {
        t.Errorf("handleRerunExpression() history = %v, want contains two [{Expression: '2 + 3', Result: 5.0}]", records)
    }
}