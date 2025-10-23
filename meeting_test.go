package meeting

import (
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	title := "My Meeting"
	now := time.Now()
	m := New(title, now)

	if m.Title != title {
		t.Errorf("expected title %q, got %q", title, m.Title)
	}

	if !m.Time.Equal(now) {
		t.Errorf("expected time %v, got %v", now, m.Time)
	}
}