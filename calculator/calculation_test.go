package calculator

import "testing"

func TestAdd(t *testing.T) {
	got := Add(2, 3)
	if got != 5 {
		t.Errorf("Expected 5, got %v", got)
	}
}

func TestSubtract(t *testing.T) {
	got := Subtract(5, 3)
	if got != 2 {
		t.Errorf("Expected 2, got %v", got)
	}
}

func TestMultiply(t *testing.T) {
	got := Multiply(4, 3)
	if got != 12 {
		t.Errorf("Expected 12, got %v", got)
	}
}

func TestDivide(t *testing.T) {
	got, err := Divide(10, 2)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if got != 5 {
		t.Errorf("Expected 5, got %v", got)
	}
}

func TestDivideByZero(t *testing.T) {
	_, err := Divide(10, 0)
	if err == nil {
		t.Error("Expected error for divide by zero, got nil")
	}
}
