package calculator

import "testing"

func TestHistoryFunctions(t *testing.T) {
	ClearHistory()
	calc := Calculation{Number1: 1, Operator: "+", Number2: 2, Result: 3}
	AddToHistory(calc)

	if len(History) != 1 {
		t.Errorf("Expected history length 1, got %d", len(History))
	}

	if History[0] != calc {
		t.Errorf("Expected %v, got %v", calc, History[0])
	}

	ClearHistory()
	if len(History) != 0 {
		t.Errorf("Expected history empty after clear, got %d", len(History))
	}
}
