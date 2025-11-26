package main

import "time"

const DateFormat = "02.01.2006"

// TimeRange represents a power outage time range
type TimeRange struct {
	From string `json:"from"` // Format: "HH:MM"
	To   string `json:"to"`   // Format: "HH:MM"
}

// GroupInternal represents internal group status (used during HTML parsing)
type GroupInternal struct {
	Name         string      `json:"name"` // e.g., "1.1", "2.2"
	HasPower     bool        `json:"has_power"`
	Outages      []TimeRange `json:"outages"`
	RawMessage   string      `json:"raw_message"` // Original text
	NextOutageAt *time.Time  `json:"next_outage_at"`
}

// DayScheduleInternal represents internal schedule for a day (used during HTML parsing)
type DayScheduleInternal struct {
	Date        string          `json:"date"`
	LastUpdated *time.Time      `json:"last_updated"`
	Groups      []GroupInternal `json:"groups"`
}

// ScheduleInternal represents internal schedule format (date > group based, used during HTML parsing)
type ScheduleInternal struct {
	Days      map[string]*DayScheduleInternal `json:"days"` // Keyed by date (DD.MM.YYYY)
	FetchedAt *time.Time                      `json:"fetched_at"`
}

// DaySchedule represents schedule information for a specific day for a group
type DaySchedule struct {
	Outages     []TimeRange `json:"outages"`
	RawMessage  string      `json:"raw_message"` // Original text
	LastUpdated *time.Time  `json:"last_updated"`
}

// GroupSchedule represents schedule information for a specific group
type GroupSchedule struct {
	Name         string                  `json:"name"` // e.g., "1.1", "2.2"
	HasPower     bool                    `json:"has_power"`
	NextOutageAt *time.Time              `json:"next_outage_at"`
	Days         map[string]*DaySchedule `json:"days"` // Keyed by date (DD.MM.YYYY)
}

// Schedule represents API response for schedule with groups as top-level entities
type Schedule struct {
	Groups    map[string]*GroupSchedule `json:"groups"` // Keyed by group number (e.g., "1.1")
	FetchedAt *time.Time                `json:"fetched_at"`
}
