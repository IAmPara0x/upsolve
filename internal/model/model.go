package model

import (
	"strings"
	"time"
)

type Status string

const (
	StatusTodo   Status = "todo"
	StatusSolved Status = "solved"
	StatusStuck  Status = "stuck"
	StatusReview Status = "review"
)

func ParseStatus(s string) (Status, bool) {
	switch s {
	case "todo", "t":
		return StatusTodo, true
	case "solved", "s", "done":
		return StatusSolved, true
	case "stuck", "u", "unsolved":
		return StatusStuck, true
	case "review", "r":
		return StatusReview, true
	}
	return "", false
}

type Note struct {
	At   time.Time `json:"at"`
	Text string    `json:"text"`
}

type Question struct {
	ID         int        `json:"id"`
	Title      string     `json:"title"`
	URL        string     `json:"url,omitempty"`
	Platform   string     `json:"platform,omitempty"`
	Difficulty string     `json:"difficulty,omitempty"`
	Status     Status     `json:"status"`
	Tags       []string   `json:"tags,omitempty"`
	Notes      []Note     `json:"notes,omitempty"`
	Attempts   int        `json:"attempts"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	SolvedAt   *time.Time `json:"solved_at,omitempty"`
}

type DB struct {
	NextID    int         `json:"next_id"`
	Questions []*Question `json:"questions"`
}

func (db *DB) Find(id int) *Question {
	for _, q := range db.Questions {
		if q.ID == id {
			return q
		}
	}
	return nil
}

func SplitTags(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(strings.ToLower(p))
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func MergeTags(existing, add []string) []string {
	seen := map[string]bool{}
	for _, t := range existing {
		seen[t] = true
	}
	out := append([]string{}, existing...)
	for _, t := range add {
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	return out
}

func RemoveTag(existing []string, drop string) []string {
	drop = strings.ToLower(strings.TrimSpace(drop))
	out := existing[:0]
	for _, t := range existing {
		if t != drop {
			out = append(out, t)
		}
	}
	return out
}
