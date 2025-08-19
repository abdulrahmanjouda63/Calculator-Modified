package history

import "errors"

// ExpressionRecord stores an expression and its result
type ExpressionRecord struct {
    Expression string
    Result     float64
}

// HistoryManager handles expression history
type HistoryManager struct {
    history []ExpressionRecord
}

func NewHistoryManager() *HistoryManager {
    return &HistoryManager{history: []ExpressionRecord{}}
}

func (hm *HistoryManager) Add(expr string, result float64) {
    hm.history = append(hm.history, ExpressionRecord{Expression: expr, Result: result})
}

func (hm *HistoryManager) GetAll() []ExpressionRecord {
    return hm.history
}

func (hm *HistoryManager) Get(index int) (ExpressionRecord, error) {
    if index < 1 || index > len(hm.history) {
        return ExpressionRecord{}, errors.New("invalid index")
    }
    return hm.history[index-1], nil
}