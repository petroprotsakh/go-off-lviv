package main

import "time"

// TimeRange represents a power outage time range
type TimeRange struct {
	From string `json:"from"` // Format: "HH:MM"
	To   string `json:"to"`   // Format: "HH:MM"
}

// GroupStatus represents the power status for a specific group
type GroupStatus struct {
	Group      string      `json:"group"`     // e.g., "1.1", "2.2"
	HasPower   bool        `json:"has_power"` // true if no outages planned for the day
	Outages    []TimeRange `json:"outages"`
	RawMessage string      `json:"raw_message"` // Original text
}

// DaySchedule represents the schedule for a single day
type DaySchedule struct {
	Date        string        `json:"date"` // Format: "25.11.2025"
	LastUpdated string        `json:"last_updated"`
	Groups      []GroupStatus `json:"groups"`
}

// Schedule holds both today and tomorrow schedules
type Schedule struct {
	Today     *DaySchedule `json:"today,omitempty"`
	Tomorrow  *DaySchedule `json:"tomorrow,omitempty"`
	FetchedAt time.Time    `json:"fetched_at"`
}
