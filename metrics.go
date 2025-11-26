package main

import (
	"encoding/json"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// Metrics tracks application usage statistics
type Metrics struct {
	mu                sync.RWMutex
	startTime         time.Time
	totalRequests     atomic.Int64
	webUIRequests     atomic.Int64
	apiRequests       atomic.Int64
	healthRequests    atomic.Int64
	uniqueIPs         map[string]time.Time
	last24Hours       []RequestLog
	scheduleSuccess   atomic.Int64
	scheduleFailed    atomic.Int64
	lastScheduleFetch time.Time
}

// RequestLog stores information about a single request
type RequestLog struct {
	Timestamp time.Time `json:"timestamp"`
	Path      string    `json:"path"`
	IP        string    `json:"ip"`
	UserAgent string    `json:"user_agent"`
}

// NewMetrics creates a new metrics tracker
func NewMetrics() *Metrics {
	return &Metrics{
		startTime:   time.Now(),
		uniqueIPs:   make(map[string]time.Time),
		last24Hours: make([]RequestLog, 0),
	}
}

// RecordRequest logs a request and updates metrics
func (m *Metrics) RecordRequest(path, ip, userAgent string) {
	m.totalRequests.Add(1)

	// Track endpoint-specific counts
	switch path {
	case "/":
		m.webUIRequests.Add(1)
	case "/api/schedule":
		m.apiRequests.Add(1)
	case "/health":
		m.healthRequests.Add(1)
	}

	// Track unique IPs
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	m.uniqueIPs[ip] = now

	// Add to recent requests log
	req := RequestLog{
		Timestamp: now,
		Path:      path,
		IP:        ip,
		UserAgent: userAgent,
	}
	m.last24Hours = append(m.last24Hours, req)

	// Clean up old data (keep only last 24 hours)
	cutoff := now.Add(-24 * time.Hour)

	// Clean old unique IPs
	for ip, lastSeen := range m.uniqueIPs {
		if lastSeen.Before(cutoff) {
			delete(m.uniqueIPs, ip)
		}
	}

	// Clean old request logs (keep last 1000 or 24 hours)
	if len(m.last24Hours) > 1000 {
		m.last24Hours = m.last24Hours[len(m.last24Hours)-1000:]
	}
	i := 0
	for _, req := range m.last24Hours {
		if req.Timestamp.After(cutoff) {
			m.last24Hours[i] = req
			i++
		}
	}
	m.last24Hours = m.last24Hours[:i]
}

// RecordScheduleFetch records a schedule fetch attempt
func (m *Metrics) RecordScheduleFetch(success bool) {
	m.mu.Lock()
	m.lastScheduleFetch = time.Now()
	m.mu.Unlock()

	if success {
		m.scheduleSuccess.Add(1)
	} else {
		m.scheduleFailed.Add(1)
	}
}

// GetStats returns current statistics
func (m *Metrics) GetStats() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	uptime := time.Since(m.startTime)
	uniqueIPCount := len(m.uniqueIPs)

	// Calculate requests per hour
	var requestsLastHour int64
	hourAgo := time.Now().Add(-1 * time.Hour)
	for _, req := range m.last24Hours {
		if req.Timestamp.After(hourAgo) {
			requestsLastHour++
		}
	}

	return map[string]interface{}{
		"uptime_seconds":         int64(uptime.Seconds()),
		"uptime_human":           uptime.Round(time.Second).String(),
		"total_requests":         m.totalRequests.Load(),
		"web_ui_requests":        m.webUIRequests.Load(),
		"api_requests":           m.apiRequests.Load(),
		"health_requests":        m.healthRequests.Load(),
		"unique_ips_24h":         uniqueIPCount,
		"requests_last_hour":     requestsLastHour,
		"schedule_fetch_success": m.scheduleSuccess.Load(),
		"schedule_fetch_failed":  m.scheduleFailed.Load(),
		"last_schedule_fetch":    m.lastScheduleFetch.Format(time.RFC3339),
		"requests_per_hour_avg":  float64(m.totalRequests.Load()) / uptime.Hours(),
	}
}

// GetRecentRequests returns recent request logs
func (m *Metrics) GetRecentRequests(limit int) []RequestLog {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if limit <= 0 || limit > len(m.last24Hours) {
		limit = len(m.last24Hours)
	}

	// Return last N requests
	start := len(m.last24Hours) - limit
	if start < 0 {
		start = 0
	}

	result := make([]RequestLog, limit)
	copy(result, m.last24Hours[start:])
	return result
}

// LoggingMiddleware wraps HTTP handlers to log requests
func LoggingMiddleware(metrics *Metrics, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Get real IP (considering reverse proxy)
		ip := r.RemoteAddr
		if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
			ip = forwarded
		}
		if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
			ip = realIP
		}

		userAgent := r.Header.Get("User-Agent")

		// Record metrics
		metrics.RecordRequest(r.URL.Path, ip, userAgent)

		// Call next handler
		next(w, r)
	}
}

// HandleMetrics serves the metrics endpoint
func (s *Server) HandleMetrics(w http.ResponseWriter, _ *http.Request) {
	stats := s.metrics.GetStats()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(stats); err != nil {
		http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
		return
	}
}

// HandleRecentRequests serves recent request logs
func (s *Server) HandleRecentRequests(w http.ResponseWriter, _ *http.Request) {
	// Get last 100 requests
	recent := s.metrics.GetRecentRequests(100)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"count":    len(recent),
		"requests": recent,
	}); err != nil {
		http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
		return
	}
}
