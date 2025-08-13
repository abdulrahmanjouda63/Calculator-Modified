package calculator

import (
	"bufio"
	"strings"
	"testing"
)

func TestReadNumber_Valid(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("42\n"))
	num, ok := ReadNumber("Enter: ", reader)
	if !ok || num != 42 {
		t.Errorf("Expected 42, got %v", num)
	}
}

func TestReadNumber_Invalid(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("abc\n"))
	_, ok := ReadNumber("Enter: ", reader)
	if ok {
		t.Error("Expected false for invalid number")
	}
}

func TestReadOperator(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("+\n"))
	op := ReadOperator("Enter op: ", reader)
	if op != "+" {
		t.Errorf("Expected '+', got '%v'", op)
	}
}
