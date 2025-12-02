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

// TemplateData wraps the schedule with JSON-encoded groups for JavaScript
type TemplateData struct {
	Groups     map[string]*GroupSchedule
	GroupsJSON string
	FetchedAt  *time.Time
}

// HandleIndex serves the static HTML root
func (s *Server) HandleIndex(w http.ResponseWriter, _ *http.Request) {
	schedule := s.fetcher.GetSchedule()
	if schedule == nil {
		http.Error(w, "Schedule not available yet. Please try again in a moment.", http.StatusServiceUnavailable)
		return
	}

	// Encode groups to JSON for JavaScript
	groupsJSON, err := json.Marshal(schedule.Groups)
	if err != nil {
		http.Error(w, "Error encoding schedule data", http.StatusInternalServerError)
		return
	}

	templateData := TemplateData{
		Groups:     schedule.Groups,
		GroupsJSON: string(groupsJSON),
		FetchedAt:  schedule.FetchedAt,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.Execute(w, templateData); err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
		return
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

// HandleFavicon serves an emoji as favicon
func (s *Server) HandleFavicon(w http.ResponseWriter, _ *http.Request) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100">
		<text y="85" font-size="90">⚡</text>
	</svg>`

	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=86400") // Cache for 1 day
	_, _ = w.Write([]byte(svg))
}

// HandleRobotsTxt serves robots.txt
func (s *Server) HandleRobotsTxt(w http.ResponseWriter, _ *http.Request) {
	robotsTxt := `User-agent: *
Allow: /
Allow: /api/schedule
Disallow: /metrics
Disallow: /health
`

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400") // Cache for 1 day
	_, _ = w.Write([]byte(robotsTxt))
}
