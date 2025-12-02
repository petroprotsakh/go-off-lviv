package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"golang.org/x/net/html"
)

const apiURL = "https://api.loe.lviv.ua/api/menus?page=1&type=photo-grafic"

// APIResponse represents the Symfony API Platform response (Hydra JSON-LD format)
// Note: The API inconsistently returns either this format or a plain array.
type APIResponse struct {
	HydraMember []Menu `json:"hydra:member"`
}

// Menu represents a menu in the API response
type Menu struct {
	MenuItems []MenuItem `json:"menuItems"`
}

// MenuItem represents an item in the menu
type MenuItem struct {
	Name    string `json:"name"`
	RawHTML string `json:"rawHtml"`
}

// FetchSchedule fetches and parses the power outage schedule from the API.
// Returns (schedule, shouldRetry, error)
func FetchSchedule() (*Schedule, bool, error) {
	now := time.Now()

	resp, err := http.Get(apiURL)
	if err != nil {
		// Network errors should retry
		return nil, true, fmt.Errorf("network error: %w", err)
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			log.Printf("WARNING: Failed to close HTTP response body: %v", err)
		}
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		// HTTP errors should retry
		return nil, true, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		// Read errors should retry
		return nil, true, fmt.Errorf("failed to read response: %w", err)
	}

	// Try to parse the response - the API may unpredictably return data in two formats:
	// 1. Hydra JSON-LD format: {"hydra:member": [...]}
	// 2. Plain array format: [...]
	var menus []Menu

	// First try the Hydra format
	var apiResp APIResponse
	hydraErr := json.Unmarshal(body, &apiResp)

	if hydraErr == nil {
		menus = apiResp.HydraMember
		log.Printf("DEBUG: Parsed API response as Hydra format (%d menus)", len(menus))
	} else {
		// Try plain array
		if err := json.Unmarshal(body, &menus); err != nil {
			log.Printf("ERROR: Failed to parse API response")
			log.Printf("  Hydra format error: %v", hydraErr)
			log.Printf("  Array format error: %v", err)
			previewLen := 200
			if len(body) < previewLen {
				previewLen = len(body)
			}
			log.Printf("DEBUG: Response body preview: %s", string(body[:previewLen]))
			return nil, false, fmt.Errorf("malformed JSON response")
		}
		log.Printf("DEBUG: Parsed API response as plain array format (%d menus)", len(menus))
	}

	if len(menus) == 0 {
		// No menus in response - not an error, just no data
		log.Printf("WARNING: No menus found in API response")
		return &Schedule{
			Groups:    make(map[string]*GroupSchedule),
			FetchedAt: &now,
		}, false, nil
	}

	schedule := &ScheduleInternal{
		Days:      make(map[string]*DayScheduleInternal),
		FetchedAt: &now,
	}

	for _, menu := range menus {
		for _, item := range menu.MenuItems {
			if item.RawHTML == "" {
				continue
			}

			daySchedule, err := parseHTML(item.RawHTML)
			if err != nil {
				log.Printf("WARNING: Failed to parse menu item '%s': %v", item.Name, err)
				continue
			}

			if daySchedule == nil || daySchedule.Date == "" {
				log.Printf("WARNING: Menu item '%s' has no valid date", item.Name)
				continue
			}

			schedule.Days[daySchedule.Date] = daySchedule
		}
	}

	if len(schedule.Days) == 0 {
		log.Printf("WARNING: No valid schedules parsed from API response")
	}

	// Calculate next outage for each group
	calculateNextOutages(schedule)

	return scheduleFromInternal(schedule), false, nil
}

// calculateNextOutages populates the NextOutageAt field for each group
func calculateNextOutages(schedule *ScheduleInternal) {
	if schedule == nil || len(schedule.Days) == 0 {
		return
	}

	now := time.Now()

	// Build a map of group -> next outage for all groups we've seen
	groupNextOutage := make(map[string]*time.Time)

	// First, collect all unique groups
	allGroups := make(map[string]bool)
	for _, daySchedule := range schedule.Days {
		for _, group := range daySchedule.Groups {
			allGroups[group.Name] = true
		}
	}

	// For each group, find the next outage across all available dates
	for groupNum := range allGroups {
		nextOutage := findNextOutageForGroup(groupNum, schedule, now)
		groupNextOutage[groupNum] = nextOutage
	}

	// Update all groups in all schedules with their next outage
	for _, daySchedule := range schedule.Days {
		for i := range daySchedule.Groups {
			group := &daySchedule.Groups[i]
			group.NextOutageAt = groupNextOutage[group.Name]
		}
	}
}

// parseOutageTime parses a date and time string into a time.Time in the specified location
func parseOutageTime(date, timeStr string, location *time.Location) (time.Time, error) {
	// Handle the special case of "24:00" as the midnight of the next day
	if timeStr == "24:00" {
		t, err := time.ParseInLocation(DateFormat+" 15:04", date+" 00:00", location)
		if err != nil {
			return time.Time{}, err
		}
		return t.AddDate(0, 0, 1), nil
	}

	return time.ParseInLocation(DateFormat+" 15:04", date+" "+timeStr, location)
}

// calculateCurrentPowerState determines if power is on RIGHT NOW for a group
// Returns true if power is on, false if currently in an outage
func calculateCurrentPowerState(gs *GroupSchedule, now time.Time) bool {
	location := now.Location()
	todayDate := now.Format(DateFormat)
	yesterdayDate := now.AddDate(0, 0, -1).Format(DateFormat)

	// Check today's schedule for outages
	if dayInfo, ok := gs.Days[todayDate]; ok && dayInfo != nil {
		if isInOutage(dayInfo.Outages, todayDate, now, location) {
			return false
		}
	}

	// Also check yesterday's schedule for outages that might cross midnight into today
	if dayInfo, ok := gs.Days[yesterdayDate]; ok && dayInfo != nil {
		if isInOutage(dayInfo.Outages, yesterdayDate, now, location) {
			return false
		}
	}

	// Not in any outage window, power is ON
	return true
}

// isInOutage checks if the current time falls within any of the outages for a given date
func isInOutage(outages []TimeRange, date string, now time.Time, location *time.Location) bool {
	for _, outage := range outages {
		outageStart, err := parseOutageTime(date, outage.From, location)
		if err != nil {
			log.Printf("WARNING: Failed to parse outage start time: %v", err)
			continue
		}

		outageEnd, err := parseOutageTime(date, outage.To, location)
		if err != nil {
			log.Printf("WARNING: Failed to parse outage end time: %v", err)
			continue
		}

		// Handle outage crossing midnight (e.g., 23:00 to 01:00)
		// In this case, end time is smaller than start time (e.g., "01:00" < "23:00")
		if outage.To < outage.From {
			// Outage crosses midnight - add a day to end time
			outageEnd = outageEnd.AddDate(0, 0, 1)
		}

		// Check if current time is within this outage window
		// Use >= and < to include start time but exclude end time
		if (now.Equal(outageStart) || now.After(outageStart)) && now.Before(outageEnd) {
			return true // In outage
		}
	}

	return false
}

// findNextOutageForGroup finds the next outage for a specific group across all available dates
// Returns the datetime of the next outage, or nil if no upcoming outage
func findNextOutageForGroup(groupNum string, schedule *ScheduleInternal, now time.Time) *time.Time {
	location := now.Location()

	// Collect all dates and sort them chronologically
	var dates []string
	for date := range schedule.Days {
		dates = append(dates, date)
	}

	// Sort dates in ascending order (chronologically)
	// Date format is DD.MM.YYYY, so we need to convert for proper sorting
	sort.Slice(dates, func(i, j int) bool {
		timeI, errI := time.ParseInLocation(DateFormat, dates[i], location)
		timeJ, errJ := time.ParseInLocation(DateFormat, dates[j], location)
		if errI != nil || errJ != nil {
			return dates[i] < dates[j] // Fallback to string comparison
		}
		return timeI.Before(timeJ)
	})

	// Iterate through all dates chronologically
	for _, date := range dates {
		daySchedule := schedule.Days[date]
		if daySchedule == nil {
			continue
		}

		// Find this group in the current date
		for _, group := range daySchedule.Groups {
			if group.Name != groupNum {
				continue
			}

			// Check all outages for this group on this date
			for _, outage := range group.Outages {
				outageTime, err := parseOutageTime(date, outage.From, location)
				if err != nil {
					log.Printf("WARNING: Failed to parse outage time for %s on %s: %v", groupNum, date, err)
					continue
				}

				// If this outage is in the future, it's the next one
				if outageTime.After(now) {
					return &outageTime
				}
			}
		}
	}

	// No future outages found across all dates
	return nil
}

// scheduleFromInternal transforms an internal date-centric schedule structure (as received from the external source)
// into a group-centric schedule which is more correct and easier to use for consumers.
func scheduleFromInternal(schedule *ScheduleInternal) *Schedule {
	now := time.Now()

	if schedule == nil {
		return &Schedule{
			Groups:    make(map[string]*GroupSchedule),
			FetchedAt: &now,
		}
	}

	// Collect all unique groups across all dates
	allGroups := make(map[string]bool)
	for _, daySchedule := range schedule.Days {
		for _, group := range daySchedule.Groups {
			allGroups[group.Name] = true
		}
	}

	// Build the group-centric response
	groupSchedules := make(map[string]*GroupSchedule)

	for groupNum := range allGroups {
		gs := &GroupSchedule{
			Name:     groupNum,
			Days:     make(map[string]*DaySchedule),
			HasPower: true, // Default to true, will be set to false if in outage
		}

		for date, daySchedule := range schedule.Days {
			// Find this group in the current date's schedule
			for _, g := range daySchedule.Groups {
				if g.Name == groupNum {
					gs.Days[date] = &DaySchedule{
						Outages:     g.Outages,
						RawMessage:  g.RawMessage,
						LastUpdated: daySchedule.LastUpdated,
					}

					// Use the first non-nil NextOutageAt we encounter
					// (calculateNextOutages ensures all instances have the same value)
					if gs.NextOutageAt == nil {
						gs.NextOutageAt = g.NextOutageAt
					}
					break
				}
			}
		}

		gs.HasPower = calculateCurrentPowerState(gs, now)
		groupSchedules[groupNum] = gs
	}

	return &Schedule{
		Groups:    groupSchedules,
		FetchedAt: schedule.FetchedAt,
	}
}

// parseHTML parses the HTML content and extracts schedule information.
// Returns nil if date cannot be extracted
func parseHTML(rawHTML string) (*DayScheduleInternal, error) {
	doc, err := html.Parse(strings.NewReader(rawHTML))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	var paragraphs []string
	var extractText func(*html.Node)
	extractText = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "p" {
			var text strings.Builder
			var collectText func(*html.Node)
			collectText = func(node *html.Node) {
				if node.Type == html.TextNode {
					text.WriteString(node.Data)
				}
				for c := node.FirstChild; c != nil; c = c.NextSibling {
					collectText(c)
				}
			}
			collectText(n)
			if t := strings.TrimSpace(text.String()); t != "" {
				paragraphs = append(paragraphs, t)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			extractText(c)
		}
	}
	extractText(doc)

	if len(paragraphs) < 2 {
		// Not enough data - return nil (no valid schedule)
		return nil, nil
	}

	daySchedule := &DayScheduleInternal{
		Groups: []GroupInternal{},
	}

	// First line - the schedule date:
	// "Графік погодинних відключень на 25.11.2025"
	dateRegex := regexp.MustCompile(`(\d{2}\.\d{2}\.\d{4})`)
	if matches := dateRegex.FindStringSubmatch(paragraphs[0]); len(matches) > 0 {
		daySchedule.Date = matches[1]
	} else {
		// No date found - this is not a valid schedule block
		return nil, nil
	}

	// Second line - last updated timestamp:
	// "Інформація станом на 12:22 25.11.2025"
	if len(paragraphs) > 1 {
		timeRegex := regexp.MustCompile(`(\d{2}:\d{2})`)
		timeMatches := timeRegex.FindStringSubmatch(paragraphs[1])
		dateMatches := dateRegex.FindStringSubmatch(paragraphs[1])

		if len(timeMatches) > 0 && len(dateMatches) > 0 {
			// Parse as time.Time with Europe/Kyiv timezone
			lastUpdatedStr := dateMatches[1] + " " + timeMatches[1]
			kyivLocation, err := time.LoadLocation("Europe/Kyiv")
			if err != nil {
				log.Printf("WARNING: Failed to load Europe/Kyiv timezone: %v", err)
				kyivLocation = time.FixedZone("EET", 2*60*60) // Fallback to UTC+2
			}

			lastUpdated, err := time.ParseInLocation(DateFormat+" 15:04", lastUpdatedStr, kyivLocation)
			if err != nil {
				log.Printf("WARNING: Failed to parse last_updated time '%s': %v", lastUpdatedStr, err)
			} else {
				daySchedule.LastUpdated = &lastUpdated
			}
		}
	}

	// Remaining lines - group statuses:
	// "Група 1.1. Електроенергія є."
	// "Група 2.1. Електроенергії немає з 17:00 до 20:30."
	// "Група 2.2. Електроенергії немає з 15:00 до 16:00, з 23:00 до 24:00."
	groupRegex := regexp.MustCompile(`Група (\d+\.\d+)\.(.+)`)

	for _, p := range paragraphs[2:] {
		if matches := groupRegex.FindStringSubmatch(p); len(matches) >= 3 {
			groupNum := matches[1]
			statusText := strings.TrimSpace(matches[2])

			status := GroupInternal{
				Name:       groupNum,
				RawMessage: p,
				Outages:    []TimeRange{},
			}

			if strings.Contains(statusText, "Електроенергія є") {
				status.HasPower = true
			} else if strings.Contains(statusText, "Електроенергії немає") {
				status.HasPower = false
				// Extract time ranges:
				// "з 17:00 до 20:30"
				timeRangeRegex := regexp.MustCompile(`з\s+(\d{2}:\d{2})\s+до\s+(\d{2}:\d{2})`)
				timeMatches := timeRangeRegex.FindAllStringSubmatch(statusText, -1)
				for _, tm := range timeMatches {
					if len(tm) >= 3 {
						status.Outages = append(status.Outages, TimeRange{
							From: tm[1],
							To:   tm[2],
						})
					}
				}
			}

			daySchedule.Groups = append(daySchedule.Groups, status)
		}
	}

	return daySchedule, nil
}
