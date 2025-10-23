package meeting

import "time"

// Meeting represents a meeting in a room-scheduler service.
type Meeting struct {
	Title string
	Time  time.Time
}

// New creates a new Meeting.
func New(title string, time time.Time) *Meeting {
	return &Meeting{
		Title: title,
		Time:  time,
	}
}