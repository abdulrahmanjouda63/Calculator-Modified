package calculator

import (
	"bufio"
	"strings"
	"testing"
)

// Test: Perform calculation (+) and exit
func TestStartMenu_PerformCalculationAndExit(t *testing.T) {
	input := "1\n5\n+\n3\n4\n" // Perform 5+3, then exit
	reader := bufio.NewReader(strings.NewReader(input))
	StartMenu(reader)

	if len(History) != 1 {
		t.Errorf("Expected history length 1, got %d", len(History))
	}
}

// Test: Invalid operator
func TestStartMenu_InvalidOperator(t *testing.T) {
	input := "1\n5\n@\n3\n4\n" // Invalid operator
	reader := bufio.NewReader(strings.NewReader(input))
	StartMenu(reader)
}

// Test: Divide by zero
func TestStartMenu_DivideByZero(t *testing.T) {
	input := "1\n5\n/\n0\n4\n"
	reader := bufio.NewReader(strings.NewReader(input))
	StartMenu(reader)
}

// Test: View history
func TestStartMenu_ViewHistory(t *testing.T) {
	input := "2\n4\n" // View history, then exit
	reader := bufio.NewReader(strings.NewReader(input))
	StartMenu(reader)
}

// Test: Clear history
func TestStartMenu_ClearHistory(t *testing.T) {
	ClearHistory()
	input := "3\n4\n" // Clear, then exit
	reader := bufio.NewReader(strings.NewReader(input))
	StartMenu(reader)
	if len(History) != 0 {
		t.Errorf("Expected history cleared, got %d", len(History))
	}
}

// Test: Invalid menu selection
func TestStartMenu_InvalidSelection(t *testing.T) {
	input := "9\n4\n" // Invalid selection, then exit
	reader := bufio.NewReader(strings.NewReader(input))
	StartMenu(reader)
}
