package seatsaero

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type DailyBudget struct {
	Limit int
	Path  string
}

type budgetState struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

func (b DailyBudget) Consume(n int) error {
	if n <= 0 {
		return nil
	}
	if b.Limit <= 0 {
		b.Limit = 1000
	}
	if b.Path == "" {
		b.Path = filepath.Join(os.TempDir(), "seats_aero_budget.json")
	}

	today := time.Now().Format("2006-01-02")
	state := budgetState{Date: today}

	if raw, err := os.ReadFile(b.Path); err == nil {
		_ = json.Unmarshal(raw, &state)
		if state.Date != today {
			state = budgetState{Date: today}
		}
	}

	if state.Count+n > b.Limit {
		return errors.New("daily API budget exceeded")
	}
	state.Count += n

	_ = os.MkdirAll(filepath.Dir(b.Path), 0o755)
	enc, _ := json.MarshalIndent(state, "", "  ")
	return os.WriteFile(b.Path, enc, 0o644)
}
