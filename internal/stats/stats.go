package stats

import (
	"sort"
	"strings"
	"time"

	"upsolve/internal/model"
)

// Filter is the set of predicates applied to the question list before
// sorting and rendering.
type Filter struct {
	Status   string
	Tag      string
	Platform string
	Search   string
}

func Apply(in []*model.Question, f Filter) []*model.Question {
	var wantStatus model.Status
	statusActive := false
	if f.Status != "" {
		s, ok := model.ParseStatus(f.Status)
		if ok {
			wantStatus = s
			statusActive = true
		}
	}
	tag := strings.ToLower(strings.TrimSpace(f.Tag))
	platform := strings.ToLower(strings.TrimSpace(f.Platform))
	search := strings.ToLower(strings.TrimSpace(f.Search))

	out := make([]*model.Question, 0, len(in))
	for _, q := range in {
		if statusActive && q.Status != wantStatus {
			continue
		}
		if tag != "" {
			found := false
			for _, t := range q.Tags {
				if t == tag {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		if platform != "" && q.Platform != platform {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(q.Title), search) {
			continue
		}
		out = append(out, q)
	}
	return out
}

// Sort orders qs in place by the given key:
// "id", "created", "title", "solved", or "updated" (default).
func Sort(qs []*model.Question, by string) {
	sort.SliceStable(qs, func(i, j int) bool {
		a, b := qs[i], qs[j]
		switch by {
		case "id":
			return a.ID < b.ID
		case "created":
			return a.CreatedAt.After(b.CreatedAt)
		case "title":
			return strings.ToLower(a.Title) < strings.ToLower(b.Title)
		case "solved":
			at, bt := time.Time{}, time.Time{}
			if a.SolvedAt != nil {
				at = *a.SolvedAt
			}
			if b.SolvedAt != nil {
				bt = *b.SolvedAt
			}
			return at.After(bt)
		default:
			return a.UpdatedAt.After(b.UpdatedAt)
		}
	})
}

type TagCount struct {
	Tag    string
	Total  int
	Solved int
}

func ByTag(qs []*model.Question) []TagCount {
	totals := map[string]int{}
	solved := map[string]int{}
	for _, q := range qs {
		for _, t := range q.Tags {
			totals[t]++
			if q.Status == model.StatusSolved {
				solved[t]++
			}
		}
	}
	out := make([]TagCount, 0, len(totals))
	for t, n := range totals {
		out = append(out, TagCount{Tag: t, Total: n, Solved: solved[t]})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Total != out[j].Total {
			return out[i].Total > out[j].Total
		}
		return out[i].Tag < out[j].Tag
	})
	return out
}

func ByPlatform(qs []*model.Question) map[string]int {
	m := map[string]int{}
	for _, q := range qs {
		if q.Platform != "" {
			m[q.Platform]++
		}
	}
	return m
}

func ByStatus(qs []*model.Question) map[model.Status]int {
	m := map[model.Status]int{}
	for _, q := range qs {
		m[q.Status]++
	}
	return m
}

func SolvedInLast(qs []*model.Question, d time.Duration) int {
	cutoff := time.Now().Add(-d)
	n := 0
	for _, q := range qs {
		if q.SolvedAt != nil && q.SolvedAt.After(cutoff) {
			n++
		}
	}
	return n
}
