package utils

import (
    "testing"
)

func TestIsNumber(t *testing.T) {
    tests := []struct {
        input    string
        expected bool
    }{
        {"123", true},
        {"-123.45", true},
        {"abc", false},
        {"", false},
    }

    for _, tt := range tests {
        t.Run(tt.input, func(t *testing.T) {
            result := IsNumber(tt.input)
            if result != tt.expected {
                t.Errorf("IsNumber(%q) = %v, want %v", tt.input, result, tt.expected)
            }
        })
    }
}

func TestParseNumber(t *testing.T) {
    tests := []struct {
        input    string
        expected float64
        err      bool
    }{
        {"123", 123.0, false},
        {"-123.45", -123.45, false},
        {"abc", 0.0, true},
    }

    for _, tt := range tests {
        t.Run(tt.input, func(t *testing.T) {
            result, err := ParseNumber(tt.input)
            if (err != nil) != tt.err {
                t.Errorf("ParseNumber(%q) error = %v, want err %v", tt.input, err, tt.err)
            }
            if !tt.err && result != tt.expected {
                t.Errorf("ParseNumber(%q) = %v, want %v", tt.input, result, tt.expected)
            }
        })
    }
}