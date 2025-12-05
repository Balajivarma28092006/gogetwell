package entry

import "time"

type Entry struct {
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	Title     string    `json:"title,omitempty"`
	Content   string    `json:"content,omitempty"`
	Mood      int       `json:"mood,omitempty"`
	Note      string    `json:"note,omitempty"`
	Items     []string  `json:"items,omitempty"`
}
