package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Rule represents a Sigma-like detection rule
type Rule struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Severity    string            `json:"severity"`
	Conditions  map[string]string `json:"conditions"`
	Status      string            `json:"status"` // stable, experimental, deprecated
	CreatedAt   time.Time         `json:"created_at"`
}

// RuleStore represents an in-memory thread-safe store for rules
type RuleStore struct {
	mu    sync.RWMutex
	rules map[string]Rule
}

func NewRuleStore() *RuleStore {
	return &RuleStore{
		rules: make(map[string]Rule),
	}
}

func (s *RuleStore) Create(r Rule) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r.CreatedAt = time.Now()
	s.rules[r.ID] = r
}

func (s *RuleStore) List() []Rule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]Rule, 0, len(s.rules))
	for _, r := range s.rules {
		list = append(list, r)
	}
	return list
}

func (s *RuleStore) Get(id string) (Rule, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.rules[id]
	return r, ok
}

func main() {
	store := NewRuleStore()

	// Seed with default rules
	store.Create(Rule{
		ID:          "RULE-001",
		Name:        "Brute Force Attempt",
		Description: "Detects multiple authentication failures",
		Severity:    "high",
		Conditions: map[string]string{
			"event_type": "failed_login",
		},
		Status: "stable",
	})

	http.HandleFunc("/api/v1/rules", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			json.NewEncoder(w).Encode(store.List())
			return
		}

		if r.Method == http.MethodPost {
			var rule Rule
			if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if rule.ID == "" {
				http.Error(w, "Rule ID is required", http.StatusBadRequest)
				return
			}
			store.Create(rule)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(rule)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})

	fmt.Println("Detection Rule Engine Service running on port 8082...")
	if err := http.ListenAndServe(":8082", nil); err != nil {
		panic(err)
	}
}
