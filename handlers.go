package main

import (
	"encoding/json"
	"html/template"
	"net/http"
	"time"
)

// Server handles HTTP requests
type Server struct {
	fetcher *ScheduleFetcher
	tmpl    *template.Template
	metrics *Metrics
}

// NewServer creates a new HTTP server
func NewServer(fetcher *ScheduleFetcher, metrics *Metrics) (*Server, error) {
	tmpl, err := template.New("index").Funcs(template.FuncMap{
		"formatTime": func(t time.Time) string {
			return t.Format("15:04:05 02.01.2006")
		},
	}).Parse(htmlTemplate)
	if err != nil {
		return nil, err
	}

	return &Server{
		fetcher: fetcher,
		tmpl:    tmpl,
		metrics: metrics,
	}, nil
}

// HandleIndex serves the static HTML root
func (s *Server) HandleIndex(w http.ResponseWriter, _ *http.Request) {
	schedule := s.fetcher.GetSchedule()
	if schedule == nil {
		http.Error(w, "Schedule not available yet. Please try again in a moment.", http.StatusServiceUnavailable)
		return
	}

	viewData := prepareViewData(schedule)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.Execute(w, viewData); err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
		return
	}
}

// ViewData represents data for template rendering
type ViewData struct {
	Today     *DaySchedule
	Tomorrow  *DaySchedule
	FetchedAt time.Time
}

// prepareViewData determines today and tomorrow schedules from actual dates
func prepareViewData(schedule *Schedule) *ViewData {
	if schedule == nil {
		return &ViewData{}
	}

	now := time.Now()
	todayDate := now.Format("02.01.2006")
	tomorrowDate := now.AddDate(0, 0, 1).Format("02.01.2006")

	return &ViewData{
		Today:     schedule.Schedules[todayDate],
		Tomorrow:  schedule.Schedules[tomorrowDate],
		FetchedAt: schedule.FetchedAt,
	}
}

// HandleAPI serves the JSON API
func (s *Server) HandleAPI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	schedule := s.fetcher.GetSchedule()
	if schedule == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		if err := json.NewEncoder(w).Encode(map[string]string{
			"error": "Schedule not available yet. Please try again in a moment.",
		}); err != nil {
			http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
			return
		}
		return
	}

	w.Header().Set("Access-Control-Allow-Origin", "*") // Enable CORS for external consumers

	if err := json.NewEncoder(w).Encode(schedule); err != nil {
		http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
		return
	}
}

// HandleHealth is a health check endpoint
func (s *Server) HandleHealth(w http.ResponseWriter, _ *http.Request) {
	schedule := s.fetcher.GetSchedule()
	status := "ok"
	if schedule == nil {
		status = "initializing"
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"status":      status,
		"last_update": schedule,
	}); err != nil {
		http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
		return
	}
}
