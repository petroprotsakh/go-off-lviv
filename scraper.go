package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"golang.org/x/net/html"
)

const apiURL = "https://api.loe.lviv.ua/api/menus?page=1&type=photo-grafic"

// APIResponse represents the Symfony API Platform response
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

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		// Malformed JSON is a data issue, log error but don't retry
		log.Printf("ERROR: Failed to parse API response JSON: %v", err)
		return nil, false, fmt.Errorf("malformed JSON response")
	}

	if len(apiResp.HydraMember) == 0 {
		// No menus in response - not an error, just no data
		log.Printf("WARNING: No menus found in API response")
		return &Schedule{
			Schedules: make(map[string]*DaySchedule),
			FetchedAt: time.Now(),
		}, false, nil
	}

	schedule := &Schedule{
		Schedules: make(map[string]*DaySchedule),
		FetchedAt: time.Now(),
	}

	for _, menu := range apiResp.HydraMember {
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

			schedule.Schedules[daySchedule.Date] = daySchedule
		}
	}

	if len(schedule.Schedules) == 0 {
		log.Printf("WARNING: No valid schedules parsed from API response")
	}

	return schedule, false, nil
}

// parseHTML parses the HTML content and extracts schedule information.
// Returns nil if date cannot be extracted
func parseHTML(rawHTML string) (*DaySchedule, error) {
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

	daySchedule := &DaySchedule{
		Groups: []GroupStatus{},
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
			daySchedule.LastUpdated = timeMatches[1] + " " + dateMatches[1]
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

			status := GroupStatus{
				Group:      groupNum,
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
