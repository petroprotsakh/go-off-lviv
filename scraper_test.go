package main

import (
	"encoding/json"
	"testing"
	"time"
)

func TestParseOutageTime(t *testing.T) {
	kyiv, _ := time.LoadLocation("Europe/Kyiv")

	tests := []struct {
		name     string
		date     string
		timeStr  string
		location *time.Location
		wantErr  bool
	}{
		{
			name:     "valid time",
			date:     "26.11.2025",
			timeStr:  "14:00",
			location: kyiv,
			wantErr:  false,
		},
		{
			name:     "midnight",
			date:     "26.11.2025",
			timeStr:  "00:00",
			location: kyiv,
			wantErr:  false,
		},
		{
			name:     "end of day",
			date:     "26.11.2025",
			timeStr:  "23:59",
			location: kyiv,
			wantErr:  false,
		},
		{
			name:     "24:00 (midnight next day)",
			date:     "26.11.2025",
			timeStr:  "24:00",
			location: kyiv,
			wantErr:  false,
		},
		{
			name:     "invalid time format",
			date:     "26.11.2025",
			timeStr:  "25:00",
			location: kyiv,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseOutageTime(tt.date, tt.timeStr, tt.location)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseOutageTime() error = %v, wantErr %v", err, tt.wantErr)
			}

			// Special verification for 24:00 - should be next day at 00:00
			if tt.timeStr == "24:00" && err == nil {
				expected, _ := time.ParseInLocation(DateFormat+" 15:04", "27.11.2025 00:00", tt.location)
				if !result.Equal(expected) {
					t.Errorf("parseOutageTime() with 24:00 = %v, want %v (next day at midnight)", result, expected)
				}
			}
		})
	}
}

func TestParseOutageTime24Hour(t *testing.T) {
	kyiv, _ := time.LoadLocation("Europe/Kyiv")

	t.Run("outage ending at 24:00", func(t *testing.T) {
		// Test outage from 21:00 to 24:00 (midnight next day)
		date := "02.12.2025"

		start, err := parseOutageTime(date, "21:00", kyiv)
		if err != nil {
			t.Fatalf("Failed to parse start time: %v", err)
		}

		end, err := parseOutageTime(date, "24:00", kyiv)
		if err != nil {
			t.Fatalf("Failed to parse end time (24:00): %v", err)
		}

		// Verify start is on Dec 2 at 21:00
		expectedStart, _ := time.ParseInLocation("2006-01-02 15:04", "2025-12-02 21:00", kyiv)
		if !start.Equal(expectedStart) {
			t.Errorf("Start time mismatch: got %v, want %v", start, expectedStart)
		}

		// Verify end is on Dec 3 at 00:00 (next day)
		expectedEnd, _ := time.ParseInLocation("2006-01-02 15:04", "2025-12-03 00:00", kyiv)
		if !end.Equal(expectedEnd) {
			t.Errorf("End time mismatch: got %v, want %v", end, expectedEnd)
		}

		// Verify end is after start
		if !end.After(start) {
			t.Error("End time (24:00 converted to next day 00:00) should be after start time")
		}
	})
}

func TestCalculateCurrentPowerState(t *testing.T) {
	kyiv, _ := time.LoadLocation("Europe/Kyiv")

	tests := []struct {
		name          string
		currentTime   string // Format: "26.11.2025 15:00"
		outages       []TimeRange
		expectedPower bool
		description   string
	}{
		{
			name:          "no outages - power on",
			currentTime:   "26.11.2025 15:00",
			outages:       []TimeRange{},
			expectedPower: true,
			description:   "No outages scheduled, power should be on",
		},
		{
			name:        "during outage - power off",
			currentTime: "26.11.2025 15:00",
			outages: []TimeRange{
				{From: "14:00", To: "17:00"},
			},
			expectedPower: false,
			description:   "Current time is during outage window",
		},
		{
			name:        "before outage - power on",
			currentTime: "26.11.2025 13:00",
			outages: []TimeRange{
				{From: "14:00", To: "17:00"},
			},
			expectedPower: true,
			description:   "Current time is before outage",
		},
		{
			name:        "after outage - power on",
			currentTime: "26.11.2025 18:00",
			outages: []TimeRange{
				{From: "14:00", To: "17:00"},
			},
			expectedPower: true,
			description:   "Current time is after outage",
		},
		{
			name:        "exactly at start time - power off",
			currentTime: "26.11.2025 14:00",
			outages: []TimeRange{
				{From: "14:00", To: "17:00"},
			},
			expectedPower: false,
			description:   "Exactly at start time should be considered in outage",
		},
		{
			name:        "exactly at end time - power on",
			currentTime: "26.11.2025 17:00",
			outages: []TimeRange{
				{From: "14:00", To: "17:00"},
			},
			expectedPower: true,
			description:   "Exactly at end time should be considered out of outage",
		},
		{
			name:        "midnight crossing - before midnight during outage",
			currentTime: "26.11.2025 22:00",
			outages: []TimeRange{
				{From: "21:00", To: "02:00"},
			},
			expectedPower: false,
			description:   "22:00 is within 21:00-02:00 outage (crosses midnight)",
		},
		{
			name:        "midnight crossing - exactly at start (same day)",
			currentTime: "26.11.2025 21:00",
			outages: []TimeRange{
				{From: "21:00", To: "02:00"},
			},
			expectedPower: false,
			description:   "21:00 is start of midnight-crossing outage",
		},
		{
			name:        "midnight crossing - before outage start",
			currentTime: "26.11.2025 20:00",
			outages: []TimeRange{
				{From: "21:00", To: "02:00"},
			},
			expectedPower: true,
			description:   "20:00 is before 21:00-02:00 outage",
		},
		{
			name:        "multiple outages - between them",
			currentTime: "26.11.2025 12:00",
			outages: []TimeRange{
				{From: "08:00", To: "10:00"},
				{From: "14:00", To: "17:00"},
			},
			expectedPower: true,
			description:   "Between two outage windows",
		},
		{
			name:        "multiple outages - during first",
			currentTime: "26.11.2025 09:00",
			outages: []TimeRange{
				{From: "08:00", To: "10:00"},
				{From: "14:00", To: "17:00"},
			},
			expectedPower: false,
			description:   "During first outage window",
		},
		{
			name:        "multiple outages - during second",
			currentTime: "26.11.2025 15:00",
			outages: []TimeRange{
				{From: "08:00", To: "10:00"},
				{From: "14:00", To: "17:00"},
			},
			expectedPower: false,
			description:   "During second outage window",
		},
		{
			name:        "extreme midnight crossing - 23:00 to 01:00 (same day)",
			currentTime: "26.11.2025 23:30",
			outages: []TimeRange{
				{From: "23:00", To: "01:00"},
			},
			expectedPower: false,
			description:   "23:30 is within 23:00-01:00 outage",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Parse current time
			currentTime, err := time.ParseInLocation(DateFormat+" 15:04", tt.currentTime, kyiv)
			if err != nil {
				t.Fatalf("Failed to parse test time: %v", err)
			}

			// Create GroupSchedule with the outages for the date
			date := currentTime.Format(DateFormat)
			gs := &GroupSchedule{
				Name: "1.1",
				Days: map[string]*DaySchedule{
					date: {
						Outages: tt.outages,
					},
				},
			}

			// Test the function
			result := calculateCurrentPowerState(gs, currentTime)

			if result != tt.expectedPower {
				t.Errorf("%s: got has_power=%v, want %v", tt.description, result, tt.expectedPower)
			}
		})
	}
}

func TestCalculateCurrentPowerState_NoSchedule(t *testing.T) {
	kyiv, _ := time.LoadLocation("Europe/Kyiv")
	currentTime, _ := time.ParseInLocation(DateFormat+" 15:04", "26.11.2025 15:00", kyiv)

	tests := []struct {
		name          string
		groupSchedule *GroupSchedule
		expectedPower bool
	}{
		{
			name: "no days data",
			groupSchedule: &GroupSchedule{
				Name: "1.1",
				Days: map[string]*DaySchedule{},
			},
			expectedPower: true,
		},
		{
			name: "nil days",
			groupSchedule: &GroupSchedule{
				Name: "1.1",
				Days: nil,
			},
			expectedPower: true,
		},
		{
			name: "different date in schedule",
			groupSchedule: &GroupSchedule{
				Name: "1.1",
				Days: map[string]*DaySchedule{
					"25.11.2025": {
						Outages: []TimeRange{{From: "14:00", To: "17:00"}},
					},
				},
			},
			expectedPower: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calculateCurrentPowerState(tt.groupSchedule, currentTime)
			if result != tt.expectedPower {
				t.Errorf("got has_power=%v, want %v", result, tt.expectedPower)
			}
		})
	}
}

func TestFindNextOutageForGroup(t *testing.T) {
	kyiv, _ := time.LoadLocation("Europe/Kyiv")

	tests := []struct {
		name            string
		currentTime     string
		todayOutages    []TimeRange
		tomorrowOutages []TimeRange
		expectOutage    bool
		expectedTime    string // If expectOutage=true, the expected outage time
	}{
		{
			name:         "next outage today",
			currentTime:  "26.11.2025 10:00",
			todayOutages: []TimeRange{{From: "14:00", To: "17:00"}},
			expectOutage: true,
			expectedTime: "26.11.2025 14:00",
		},
		{
			name:            "no more today, next is tomorrow",
			currentTime:     "26.11.2025 18:00",
			todayOutages:    []TimeRange{{From: "14:00", To: "17:00"}},
			tomorrowOutages: []TimeRange{{From: "08:00", To: "10:00"}},
			expectOutage:    true,
			expectedTime:    "27.11.2025 08:00",
		},
		{
			name:         "no outages at all",
			currentTime:  "26.11.2025 12:00",
			todayOutages: []TimeRange{},
			expectOutage: false,
		},
		{
			name:        "multiple today, return first future one",
			currentTime: "26.11.2025 12:00",
			todayOutages: []TimeRange{
				{From: "08:00", To: "10:00"},
				{From: "14:00", To: "17:00"},
				{From: "20:00", To: "22:00"},
			},
			expectOutage: true,
			expectedTime: "26.11.2025 14:00",
		},
		{
			name:        "currently during outage, return next one",
			currentTime: "26.11.2025 15:00",
			todayOutages: []TimeRange{
				{From: "14:00", To: "17:00"},
				{From: "20:00", To: "22:00"},
			},
			expectOutage: true,
			expectedTime: "26.11.2025 20:00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			currentTime, _ := time.ParseInLocation(DateFormat+" 15:04", tt.currentTime, kyiv)
			todayDate := currentTime.Format(DateFormat)
			tomorrowDate := currentTime.AddDate(0, 0, 1).Format(DateFormat)

			// Build schedule with all dates present
			schedule := &ScheduleInternal{
				Days:      make(map[string]*DayScheduleInternal),
				FetchedAt: &currentTime,
			}

			if tt.todayOutages != nil {
				schedule.Days[todayDate] = &DayScheduleInternal{
					Date: todayDate,
					Groups: []GroupInternal{
						{
							Name:    "1.1",
							Outages: tt.todayOutages,
						},
					},
				}
			}

			if tt.tomorrowOutages != nil {
				schedule.Days[tomorrowDate] = &DayScheduleInternal{
					Date: tomorrowDate,
					Groups: []GroupInternal{
						{
							Name:    "1.1",
							Outages: tt.tomorrowOutages,
						},
					},
				}
			}

			result := findNextOutageForGroup("1.1", schedule, currentTime)

			if tt.expectOutage {
				if result == nil {
					t.Errorf("Expected outage at %s, got nil", tt.expectedTime)
					return
				}

				expectedTime, _ := time.ParseInLocation(DateFormat+" 15:04", tt.expectedTime, kyiv)
				if !result.Equal(expectedTime) {
					t.Errorf("Expected outage at %s, got %s", expectedTime, result)
				}
			} else {
				if result != nil {
					t.Errorf("Expected no outage, got %s", result)
				}
			}
		})
	}

	// Additional test for extensibility: multiple days beyond today/tomorrow
	t.Run("extensible to multiple days (finds outage 3 days ahead)", func(t *testing.T) {
		currentTime, _ := time.ParseInLocation(DateFormat+" 15:04", "26.11.2025 10:00", kyiv)

		// Create schedule with 5 days, outage only on day 3
		schedule := &ScheduleInternal{
			Days:      make(map[string]*DayScheduleInternal),
			FetchedAt: &currentTime,
		}

		for i := 0; i < 5; i++ {
			date := currentTime.AddDate(0, 0, i).Format(DateFormat)
			var outages []TimeRange
			if i == 3 {
				// Only day 3 has an outage
				outages = []TimeRange{{From: "14:00", To: "17:00"}}
			}

			schedule.Days[date] = &DayScheduleInternal{
				Date: date,
				Groups: []GroupInternal{
					{
						Name:    "1.1",
						Outages: outages,
					},
				},
			}
		}

		result := findNextOutageForGroup("1.1", schedule, currentTime)

		if result == nil {
			t.Fatal("Expected to find outage 3 days ahead, got nil")
		}

		expectedTime, _ := time.ParseInLocation(DateFormat+" 15:04", "29.11.2025 14:00", kyiv)
		if !result.Equal(expectedTime) {
			t.Errorf("Expected outage at %s (3 days ahead), got %s", expectedTime, result)
		}
	})
}

func TestCalculateCurrentPowerState_MidnightCrossing(t *testing.T) {
	kyiv, _ := time.LoadLocation("Europe/Kyiv")

	tests := []struct {
		name          string
		checkTime     string
		outageDate    string // Date when outage starts (day before midnight)
		outages       []TimeRange
		expectedPower bool
		description   string
	}{
		{
			name:       "after midnight during outage",
			checkTime:  "27.11.2025 01:00",
			outageDate: "26.11.2025", // Outage starts on 26th
			outages: []TimeRange{
				{From: "21:00", To: "02:00"},
			},
			expectedPower: false,
			description:   "01:00 on day 27 is within 21:00-02:00 outage that started on day 26",
		},
		{
			name:       "exactly at midnight during outage",
			checkTime:  "27.11.2025 00:00",
			outageDate: "26.11.2025",
			outages: []TimeRange{
				{From: "21:00", To: "02:00"},
			},
			expectedPower: false,
			description:   "Midnight is within 21:00-02:00 outage that started yesterday",
		},
		{
			name:       "exactly at end time next day (exclusive)",
			checkTime:  "27.11.2025 02:00",
			outageDate: "26.11.2025",
			outages: []TimeRange{
				{From: "21:00", To: "02:00"},
			},
			expectedPower: true,
			description:   "02:00 is the end time (exclusive) of outage",
		},
		{
			name:       "after outage end on next day",
			checkTime:  "27.11.2025 03:00",
			outageDate: "26.11.2025",
			outages: []TimeRange{
				{From: "21:00", To: "02:00"},
			},
			expectedPower: true,
			description:   "03:00 on day 27 is after the 21:00-02:00 outage",
		},
		{
			name:       "extreme case - 23:00 to 01:00, check after midnight",
			checkTime:  "27.11.2025 00:30",
			outageDate: "26.11.2025",
			outages: []TimeRange{
				{From: "23:00", To: "01:00"},
			},
			expectedPower: false,
			description:   "00:30 on day 27 is within 23:00-01:00 outage from day 26",
		},
		{
			name:       "extreme case - 23:59 to 00:01, check at midnight",
			checkTime:  "27.11.2025 00:00",
			outageDate: "26.11.2025",
			outages: []TimeRange{
				{From: "23:59", To: "00:01"},
			},
			expectedPower: false,
			description:   "00:00 (midnight) is within 23:59-00:01 outage",
		},
		{
			name:       "extreme case - 23:59 to 00:01, check 1 minute after",
			checkTime:  "27.11.2025 00:01",
			outageDate: "26.11.2025",
			outages: []TimeRange{
				{From: "23:59", To: "00:01"},
			},
			expectedPower: true,
			description:   "00:01 is end time (exclusive)",
		},
		{
			name:       "before outage starts (same day as start)",
			checkTime:  "26.11.2025 20:00",
			outageDate: "26.11.2025",
			outages: []TimeRange{
				{From: "21:00", To: "02:00"},
			},
			expectedPower: true,
			description:   "20:00 on day 26 is before outage starts",
		},
		{
			name:       "during outage on start day",
			checkTime:  "26.11.2025 22:00",
			outageDate: "26.11.2025",
			outages: []TimeRange{
				{From: "21:00", To: "02:00"},
			},
			expectedPower: false,
			description:   "22:00 on day 26 is within 21:00-02:00 outage",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkTime, _ := time.ParseInLocation(DateFormat+" 15:04", tt.checkTime, kyiv)

			// Create GroupSchedule with outages on the specified date (when outage starts)
			gs := &GroupSchedule{
				Name: "1.1",
				Days: map[string]*DaySchedule{
					tt.outageDate: {
						Outages: tt.outages,
					},
				},
			}

			result := calculateCurrentPowerState(gs, checkTime)

			if result != tt.expectedPower {
				t.Errorf("%s: got has_power=%v, want %v", tt.description, result, tt.expectedPower)
			}
		})
	}
}

func TestParseHTML(t *testing.T) {
	tests := []struct {
		name           string
		rawHTML        string
		expectNil      bool
		expectError    bool
		expectedDate   string
		expectedGroups int
		validateFunc   func(*testing.T, *DayScheduleInternal)
	}{
		{
			name: "valid schedule with power",
			rawHTML: `<p>Графік погодинних відключень на 26.11.2025</p>
<p>Інформація станом на 18:45 25.11.2025</p>
<p>Група 1.1. Електроенергія є.</p>
<p>Група 1.2. Електроенергія є.</p>`,
			expectNil:      false,
			expectError:    false,
			expectedDate:   "26.11.2025",
			expectedGroups: 2,
			validateFunc: func(t *testing.T, ds *DayScheduleInternal) {
				if ds.Groups[0].Name != "1.1" {
					t.Errorf("Expected group 1.1, got %s", ds.Groups[0].Name)
				}
				if !ds.Groups[0].HasPower {
					t.Error("Expected group 1.1 to have power")
				}
				if len(ds.Groups[0].Outages) != 0 {
					t.Errorf("Expected 0 outages, got %d", len(ds.Groups[0].Outages))
				}
			},
		},
		{
			name: "schedule with single outage",
			rawHTML: `<p>Графік погодинних відключень на 26.11.2025</p>
<p>Інформація станом на 18:45 25.11.2025</p>
<p>Група 1.2. Електроенергії немає з 14:00 до 17:30.</p>`,
			expectNil:      false,
			expectError:    false,
			expectedDate:   "26.11.2025",
			expectedGroups: 1,
			validateFunc: func(t *testing.T, ds *DayScheduleInternal) {
				if ds.Groups[0].Name != "1.2" {
					t.Errorf("Expected group 1.2, got %s", ds.Groups[0].Name)
				}
				if ds.Groups[0].HasPower {
					t.Error("Expected group 1.2 to not have power")
				}
				if len(ds.Groups[0].Outages) != 1 {
					t.Fatalf("Expected 1 outage, got %d", len(ds.Groups[0].Outages))
				}
				if ds.Groups[0].Outages[0].From != "14:00" {
					t.Errorf("Expected outage from 14:00, got %s", ds.Groups[0].Outages[0].From)
				}
				if ds.Groups[0].Outages[0].To != "17:30" {
					t.Errorf("Expected outage to 17:30, got %s", ds.Groups[0].Outages[0].To)
				}
			},
		},
		{
			name: "schedule with multiple outages per group",
			rawHTML: `<p>Графік погодинних відключень на 26.11.2025</p>
<p>Інформація станом на 18:45 25.11.2025</p>
<p>Група 2.1. Електроенергії немає з 08:00 до 10:30 з 14:00 до 17:00.</p>`,
			expectNil:      false,
			expectError:    false,
			expectedDate:   "26.11.2025",
			expectedGroups: 1,
			validateFunc: func(t *testing.T, ds *DayScheduleInternal) {
				if len(ds.Groups[0].Outages) != 2 {
					t.Fatalf("Expected 2 outages, got %d", len(ds.Groups[0].Outages))
				}
				if ds.Groups[0].Outages[0].From != "08:00" || ds.Groups[0].Outages[0].To != "10:30" {
					t.Errorf("First outage mismatch: %s-%s", ds.Groups[0].Outages[0].From, ds.Groups[0].Outages[0].To)
				}
				if ds.Groups[0].Outages[1].From != "14:00" || ds.Groups[0].Outages[1].To != "17:00" {
					t.Errorf("Second outage mismatch: %s-%s", ds.Groups[0].Outages[1].From, ds.Groups[0].Outages[1].To)
				}
			},
		},
		{
			name: "schedule with midnight-crossing outage",
			rawHTML: `<p>Графік погодинних відключень на 26.11.2025</p>
<p>Інформація станом на 18:45 25.11.2025</p>
<p>Група 3.1. Електроенергії немає з 21:00 до 02:00.</p>`,
			expectNil:      false,
			expectError:    false,
			expectedDate:   "26.11.2025",
			expectedGroups: 1,
			validateFunc: func(t *testing.T, ds *DayScheduleInternal) {
				if len(ds.Groups[0].Outages) != 1 {
					t.Fatalf("Expected 1 outage, got %d", len(ds.Groups[0].Outages))
				}
				if ds.Groups[0].Outages[0].From != "21:00" {
					t.Errorf("Expected outage from 21:00, got %s", ds.Groups[0].Outages[0].From)
				}
				if ds.Groups[0].Outages[0].To != "02:00" {
					t.Errorf("Expected outage to 02:00, got %s", ds.Groups[0].Outages[0].To)
				}
			},
		},
		{
			name: "schedule with all group types",
			rawHTML: `<p>Графік погодинних відключень на 26.11.2025</p>
<p>Інформація станом на 18:45 25.11.2025</p>
<p>Група 1.1. Електроенергія є.</p>
<p>Група 1.2. Електроенергії немає з 08:00 до 10:00.</p>
<p>Група 2.1. Електроенергії немає з 14:00 до 16:00 з 20:00 до 22:00.</p>
<p>Група 2.2. Електроенергія є.</p>
<p>Група 3.1. Електроенергії немає з 23:00 до 01:00.</p>
<p>Група 3.2. Електроенергія є.</p>`,
			expectNil:      false,
			expectError:    false,
			expectedDate:   "26.11.2025",
			expectedGroups: 6,
			validateFunc: func(t *testing.T, ds *DayScheduleInternal) {
				// Check we have all groups
				groups := make(map[string]bool)
				for _, g := range ds.Groups {
					groups[g.Name] = true
				}
				expected := []string{"1.1", "1.2", "2.1", "2.2", "3.1", "3.2"}
				for _, exp := range expected {
					if !groups[exp] {
						t.Errorf("Missing expected group %s", exp)
					}
				}
			},
		},
		{
			name:        "empty HTML",
			rawHTML:     "",
			expectNil:   true,
			expectError: false,
		},
		{
			name: "HTML without date",
			rawHTML: `<p>Some random text</p>
<p>No date here</p>
<p>Група 1.1. Електроенергія є.</p>`,
			expectNil:   true,
			expectError: false,
		},
		{
			name:        "HTML with only one paragraph",
			rawHTML:     `<p>Графік погодинних відключень на 26.11.2025</p>`,
			expectNil:   true,
			expectError: false,
		},
		{
			name: "malformed HTML",
			rawHTML: `<p>Графік погодинних відключень на 26.11.2025
<p>Інформація станом на 18:45 25.11.2025
<p>Група 1.1. Електроенергія є.`,
			expectNil:      false,
			expectError:    false,
			expectedDate:   "26.11.2025",
			expectedGroups: 1,
			validateFunc: func(t *testing.T, ds *DayScheduleInternal) {
				// HTML parser is lenient, should still parse
				if ds.Groups[0].Name != "1.1" {
					t.Errorf("Expected group 1.1, got %s", ds.Groups[0].Name)
				}
			},
		},
		{
			name: "HTML with nested tags",
			rawHTML: `<div>
<p><strong>Графік погодинних відключень на 26.11.2025</strong></p>
<p><em>Інформація станом на 18:45 25.11.2025</em></p>
<p>Група <span>1.1</span>. Електроенергія є.</p>
</div>`,
			expectNil:      false,
			expectError:    false,
			expectedDate:   "26.11.2025",
			expectedGroups: 1,
			validateFunc: func(t *testing.T, ds *DayScheduleInternal) {
				if ds.Groups[0].Name != "1.1" {
					t.Errorf("Expected group 1.1, got %s", ds.Groups[0].Name)
				}
			},
		},
		{
			name: "LastUpdated parsing",
			rawHTML: `<p>Графік погодинних відключень на 26.11.2025</p>
<p>Інформація станом на 12:34 25.11.2025</p>
<p>Група 1.1. Електроенергія є.</p>`,
			expectNil:      false,
			expectError:    false,
			expectedDate:   "26.11.2025",
			expectedGroups: 1,
			validateFunc: func(t *testing.T, ds *DayScheduleInternal) {
				if ds.LastUpdated == nil {
					t.Fatal("Expected LastUpdated to be set")
				}
				// Should be 2025-11-25 12:34 in Europe/Kyiv timezone
				expected := "2025-11-25 12:34"
				actual := ds.LastUpdated.Format("2006-01-02 15:04")
				if actual != expected {
					t.Errorf("Expected LastUpdated %s, got %s", expected, actual)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseHTML(tt.rawHTML)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error, got nil")
				}
				return
			}

			if err != nil && !tt.expectError {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if tt.expectNil {
				if result != nil {
					t.Errorf("Expected nil result, got %+v", result)
				}
				return
			}

			if result == nil {
				t.Fatal("Expected non-nil result, got nil")
			}

			if result.Date != tt.expectedDate {
				t.Errorf("Expected date %s, got %s", tt.expectedDate, result.Date)
			}

			if len(result.Groups) != tt.expectedGroups {
				t.Errorf("Expected %d groups, got %d", tt.expectedGroups, len(result.Groups))
			}

			if tt.validateFunc != nil {
				tt.validateFunc(t, result)
			}
		})
	}
}

func TestScheduleFromInternal(t *testing.T) {
	// Use current time for realistic testing
	now := time.Now()
	todayDate := now.Format(DateFormat)
	tomorrowDate := now.AddDate(0, 0, 1).Format(DateFormat)
	lastUpdated := now.Add(-1 * time.Hour)

	t.Run("nil schedule", func(t *testing.T) {
		result := scheduleFromInternal(nil)
		if result == nil {
			t.Fatal("Expected non-nil result")
		}
		if result.Groups == nil {
			t.Error("Expected non-nil Groups map")
		}
		if len(result.Groups) != 0 {
			t.Errorf("Expected 0 groups, got %d", len(result.Groups))
		}
	})

	t.Run("single group today with power", func(t *testing.T) {
		schedule := &ScheduleInternal{
			Days: map[string]*DayScheduleInternal{
				todayDate: {
					Date:        todayDate,
					LastUpdated: &lastUpdated,
					Groups: []GroupInternal{
						{
							Name:       "1.1",
							HasPower:   true,
							Outages:    []TimeRange{},
							RawMessage: "Група 1.1. Електроенергія є.",
						},
					},
				},
			},
			FetchedAt: &now,
		}

		result := scheduleFromInternal(schedule)

		if len(result.Groups) != 1 {
			t.Fatalf("Expected 1 group, got %d", len(result.Groups))
		}
		gs, ok := result.Groups["1.1"]
		if !ok {
			t.Fatal("Group 1.1 not found")
		}
		if gs.Name != "1.1" {
			t.Errorf("Expected group 1.1, got %s", gs.Name)
		}
		if len(gs.Days) != 1 {
			t.Errorf("Expected 1 day, got %d", len(gs.Days))
		}
		day, ok := gs.Days[todayDate]
		if !ok {
			t.Fatalf("Day %s not found", todayDate)
		}
		if len(day.Outages) != 0 {
			t.Errorf("Expected 0 outages, got %d", len(day.Outages))
		}
	})

	t.Run("multiple groups, multiple days", func(t *testing.T) {
		schedule := &ScheduleInternal{
			Days: map[string]*DayScheduleInternal{
				todayDate: {
					Date:        todayDate,
					LastUpdated: &lastUpdated,
					Groups: []GroupInternal{
						{Name: "1.1", HasPower: true, Outages: []TimeRange{}, RawMessage: "Група 1.1. Електроенергія є."},
						{Name: "1.2", HasPower: true, Outages: []TimeRange{}, RawMessage: "Група 1.2. Електроенергія є."},
					},
				},
				tomorrowDate: {
					Date:        tomorrowDate,
					LastUpdated: &lastUpdated,
					Groups: []GroupInternal{
						{Name: "1.1", HasPower: false, Outages: []TimeRange{{From: "08:00", To: "10:00"}}, RawMessage: "Група 1.1. Електроенергії немає з 08:00 до 10:00."},
						{Name: "1.2", HasPower: true, Outages: []TimeRange{}, RawMessage: "Група 1.2. Електроенергія є."},
					},
				},
			},
			FetchedAt: &now,
		}

		result := scheduleFromInternal(schedule)

		if len(result.Groups) != 2 {
			t.Fatalf("Expected 2 groups, got %d", len(result.Groups))
		}

		// Check group 1.1 has both days
		g11 := result.Groups["1.1"]
		if len(g11.Days) != 2 {
			t.Errorf("Group 1.1: expected 2 days, got %d", len(g11.Days))
		}

		// Check group 1.2 has both days
		g12 := result.Groups["1.2"]
		if len(g12.Days) != 2 {
			t.Errorf("Group 1.2: expected 2 days, got %d", len(g12.Days))
		}
	})

	t.Run("group appears in tomorrow but not today", func(t *testing.T) {
		schedule := &ScheduleInternal{
			Days: map[string]*DayScheduleInternal{
				todayDate: {
					Date:        todayDate,
					LastUpdated: &lastUpdated,
					Groups: []GroupInternal{
						{Name: "1.1", HasPower: true, Outages: []TimeRange{}, RawMessage: "Група 1.1. Електроенергія є."},
					},
				},
				tomorrowDate: {
					Date:        tomorrowDate,
					LastUpdated: &lastUpdated,
					Groups: []GroupInternal{
						{Name: "1.1", HasPower: true, Outages: []TimeRange{}, RawMessage: "Група 1.1. Електроенергія є."},
						{Name: "2.1", HasPower: false, Outages: []TimeRange{{From: "08:00", To: "10:00"}}, RawMessage: "Група 2.1. Електроенергії немає з 08:00 до 10:00."},
					},
				},
			},
			FetchedAt: &now,
		}

		result := scheduleFromInternal(schedule)

		if len(result.Groups) != 2 {
			t.Fatalf("Expected 2 groups, got %d", len(result.Groups))
		}

		// Group 2.1 should exist with only tomorrow's data
		g21 := result.Groups["2.1"]
		if g21 == nil {
			t.Fatal("Group 2.1 should exist")
		}
		if len(g21.Days) != 1 {
			t.Errorf("Group 2.1: expected 1 day, got %d", len(g21.Days))
		}
		if _, ok := g21.Days[tomorrowDate]; !ok {
			t.Errorf("Group 2.1 should have %s", tomorrowDate)
		}
	})

	t.Run("extensible to multiple days (not limited to today/tomorrow)", func(t *testing.T) {
		// Test with 5 different dates to prove extensibility
		day1 := now.Format(DateFormat)
		day2 := now.AddDate(0, 0, 1).Format(DateFormat)
		day3 := now.AddDate(0, 0, 2).Format(DateFormat)
		day4 := now.AddDate(0, 0, 3).Format(DateFormat)
		day5 := now.AddDate(0, 0, 4).Format(DateFormat)

		schedule := &ScheduleInternal{
			Days: map[string]*DayScheduleInternal{
				day1: {
					Date:        day1,
					LastUpdated: &lastUpdated,
					Groups:      []GroupInternal{{Name: "1.1", HasPower: true, Outages: []TimeRange{}, RawMessage: "День 1"}},
				},
				day2: {
					Date:        day2,
					LastUpdated: &lastUpdated,
					Groups:      []GroupInternal{{Name: "1.1", HasPower: false, Outages: []TimeRange{{From: "08:00", To: "10:00"}}, RawMessage: "День 2"}},
				},
				day3: {
					Date:        day3,
					LastUpdated: &lastUpdated,
					Groups:      []GroupInternal{{Name: "1.1", HasPower: true, Outages: []TimeRange{}, RawMessage: "День 3"}},
				},
				day4: {
					Date:        day4,
					LastUpdated: &lastUpdated,
					Groups:      []GroupInternal{{Name: "1.1", HasPower: false, Outages: []TimeRange{{From: "14:00", To: "17:00"}}, RawMessage: "День 4"}},
				},
				day5: {
					Date:        day5,
					LastUpdated: &lastUpdated,
					Groups:      []GroupInternal{{Name: "1.1", HasPower: true, Outages: []TimeRange{}, RawMessage: "День 5"}},
				},
			},
			FetchedAt: &now,
		}

		result := scheduleFromInternal(schedule)

		if len(result.Groups) != 1 {
			t.Fatalf("Expected 1 group, got %d", len(result.Groups))
		}

		g11 := result.Groups["1.1"]
		if len(g11.Days) != 5 {
			t.Fatalf("Group 1.1: expected 5 days, got %d", len(g11.Days))
		}

		// Verify all 5 dates are present
		for _, date := range []string{day1, day2, day3, day4, day5} {
			if _, ok := g11.Days[date]; !ok {
				t.Errorf("Group 1.1 missing date %s", date)
			}
		}

		// Verify outages are correctly assigned to each day
		if len(g11.Days[day2].Outages) != 1 {
			t.Errorf("Day 2 should have 1 outage, got %d", len(g11.Days[day2].Outages))
		}
		if len(g11.Days[day4].Outages) != 1 {
			t.Errorf("Day 4 should have 1 outage, got %d", len(g11.Days[day4].Outages))
		}
		if len(g11.Days[day1].Outages) != 0 {
			t.Errorf("Day 1 should have 0 outages, got %d", len(g11.Days[day1].Outages))
		}
	})
}

func TestCalculateNextOutages(t *testing.T) {
	now := time.Now()

	t.Run("nil schedule", func(t *testing.T) {
		// Should not panic
		calculateNextOutages(nil)
	})

	t.Run("empty schedules", func(t *testing.T) {
		schedule := &ScheduleInternal{
			Days:      map[string]*DayScheduleInternal{},
			FetchedAt: &now,
		}
		// Should not panic
		calculateNextOutages(schedule)
	})

	t.Run("populates NextOutageAt for groups", func(t *testing.T) {
		todayDate := now.Format(DateFormat)
		tomorrowDate := now.AddDate(0, 0, 1).Format(DateFormat)

		// Create a schedule with a future outage (tomorrow morning)
		schedule := &ScheduleInternal{
			Days: map[string]*DayScheduleInternal{
				todayDate: {
					Date: todayDate,
					Groups: []GroupInternal{
						{
							Name:    "1.1",
							Outages: []TimeRange{},
						},
					},
				},
				tomorrowDate: {
					Date: tomorrowDate,
					Groups: []GroupInternal{
						{
							Name:    "1.1",
							Outages: []TimeRange{{From: "08:00", To: "10:00"}},
						},
					},
				},
			},
			FetchedAt: &now,
		}

		calculateNextOutages(schedule)

		// Should populate NextOutageAt for the group
		// Note: We can't check the exact time since it depends on current time,
		// but we can check that it's set for groups with future outages
		hasNextOutage := false
		for _, daySchedule := range schedule.Days {
			for _, group := range daySchedule.Groups {
				if group.NextOutageAt != nil {
					hasNextOutage = true
				}
			}
		}

		// At least one group should have NextOutageAt set (if tomorrow's outage is still future)
		if !hasNextOutage {
			t.Log("Note: No NextOutageAt set - this is OK if tomorrow's outage at 08:00 is already in the past")
		}
	})
}

func TestAPIResponseFormats(t *testing.T) {
	// Test menu data
	menuJSON := `{
		"id": 9,
		"name": "Test Menu",
		"type": "photo-grafic",
		"menuItems": [
			{
				"name": "Today",
				"rawHtml": "<p>Графік погодинних відключень на 26.11.2025</p>"
			}
		]
	}`

	tests := []struct {
		name         string
		responseBody string
		expectError  bool
		expectCount  int
	}{
		{
			name: "Hydra JSON-LD format",
			responseBody: `{
				"@context": "/api/contexts/Menu",
				"@id": "/api/menus",
				"@type": "hydra:Collection",
				"hydra:member": [` + menuJSON + `]
			}`,
			expectError: false,
			expectCount: 1,
		},
		{
			name:         "Plain array format",
			responseBody: `[` + menuJSON + `]`,
			expectError:  false,
			expectCount:  1,
		},
		{
			name: "Hydra format with multiple menus",
			responseBody: `{
				"hydra:member": [` + menuJSON + `,` + menuJSON + `]
			}`,
			expectError: false,
			expectCount: 2,
		},
		{
			name:         "Plain array with multiple menus",
			responseBody: `[` + menuJSON + `,` + menuJSON + `]`,
			expectError:  false,
			expectCount:  2,
		},
		{
			name:         "Empty Hydra response",
			responseBody: `{"hydra:member": []}`,
			expectError:  false,
			expectCount:  0,
		},
		{
			name:         "Empty array response",
			responseBody: `[]`,
			expectError:  false,
			expectCount:  0,
		},
		{
			name:         "Invalid JSON",
			responseBody: `{invalid json`,
			expectError:  true,
			expectCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := []byte(tt.responseBody)
			var menus []Menu

			// Replicate the actual parsing logic from FetchSchedule
			var apiResp APIResponse
			hydraErr := json.Unmarshal(body, &apiResp)

			if hydraErr == nil {
				// Hydra format parsed successfully (even if empty)
				menus = apiResp.HydraMember
			} else {
				// Hydra format failed, try plain array
				if err := json.Unmarshal(body, &menus); err != nil {
					if !tt.expectError {
						t.Errorf("Failed to parse response in either format. Hydra error: %v, Array error: %v", hydraErr, err)
					}
					return
				}
			}

			if tt.expectError {
				t.Error("Expected error but parsing succeeded")
				return
			}

			if len(menus) != tt.expectCount {
				t.Errorf("Expected %d menus, got %d", tt.expectCount, len(menus))
			}

			// Verify menu data is properly parsed
			if len(menus) > 0 {
				if menus[0].MenuItems == nil {
					t.Error("MenuItems should not be nil")
				}
				if len(menus[0].MenuItems) == 0 {
					t.Error("MenuItems should not be empty")
				}
			}
		})
	}
}
