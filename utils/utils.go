package utils

import "strconv"

// IsNumber checks if a string is a valid number
func IsNumber(s string) bool {
    _, err := strconv.ParseFloat(s, 64)
    return err == nil
}

// ParseNumber converts a string to a float64
func ParseNumber(s string) (float64, error) {
    return strconv.ParseFloat(s, 64)
}