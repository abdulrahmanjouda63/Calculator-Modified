package history

import (
    "reflect"
    "testing"
)

func TestHistoryManager(t *testing.T) {
    hm := NewHistoryManager()

    t.Run("Add and GetAll", func(t *testing.T) {
        hm.Add("2 + 3", 5.0)
        hm.Add("3 * 4", 12.0)

        expected := []ExpressionRecord{
            {Expression: "2 + 3", Result: 5.0},
            {Expression: "3 * 4", Result: 12.0},
        }
        got := hm.GetAll()

        if !reflect.DeepEqual(got, expected) {
            t.Errorf("GetAll() = %v, want %v", got, expected)
        }
    })

    t.Run("Get valid index", func(t *testing.T) {
        record, err := hm.Get(1)
        if err != nil {
            t.Errorf("Get(1) unexpected error: %v", err)
        }
        expected := ExpressionRecord{Expression: "2 + 3", Result: 5.0}
        if !reflect.DeepEqual(record, expected) {
            t.Errorf("Get(1) = %v, want %v", record, expected)
        }
    })

    t.Run("Get invalid index", func(t *testing.T) {
        _, err := hm.Get(3)
        if err == nil || err.Error() != "invalid index" {
            t.Errorf("Get(3) expected error: invalid index, got: %v", err)
        }
    })

    t.Run("Get zero index", func(t *testing.T) {
        _, err := hm.Get(0)
        if err == nil || err.Error() != "invalid index" {
            t.Errorf("Get(0) expected error: invalid index, got: %v", err)
        }
    })
}