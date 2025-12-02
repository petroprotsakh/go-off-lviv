package main

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"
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
	groupedRequests   map[string]*RequestGroup
	scheduleSuccess   atomic.Int64
	scheduleFailed    atomic.Int64
	lastScheduleFetch time.Time
}

// RequestGroup stores aggregated information about requests
type RequestGroup struct {
	Path      string    `json:"path"`
	IP        string    `json:"ip"`
	UserAgent string    `json:"user_agent"`
	Count     int       `json:"count"`
	FirstSeen time.Time `json:"first_seen"`
	LastSeen  time.Time `json:"last_seen"`
	groupKey  string    // internal key for grouping
}

// NewMetrics creates a new metrics tracker
func NewMetrics() *Metrics {
	return &Metrics{
		startTime:       time.Now(),
		uniqueIPs:       make(map[string]time.Time),
		groupedRequests: make(map[string]*RequestGroup),
	}
}

// stripPort removes the port from an IP address
func stripPort(addr string) string {
	if idx := strings.LastIndex(addr, ":"); idx != -1 {
		colonCount := strings.Count(addr, ":")
		if colonCount == 1 {
			return addr[:idx]
		} else if colonCount > 1 {
			// Likely IPv6 - check if it's wrapped in brackets [::1]:port
			if strings.HasPrefix(addr, "[") {
				if endBracket := strings.Index(addr, "]"); endBracket != -1 {
					return addr[1:endBracket]
				}
			}
			return addr
		}
	}
	return addr
}

// excludedPaths lists paths that should not appear in detailed metrics
// These are typically automated requests that don't represent actual user activity
var excludedPaths = map[string]bool{
	"/favicon.ico":                      true, // Browser
	"/robots.txt":                       true, // Crawler
	"/apple-touch-icon.png":             true, // iOS Safari
	"/apple-touch-icon-precomposed.png": true, // iOS Safari
	"/.well-known/appspecific/com.chrome.devtools.json": true, // Chrome DevTools noise
}

// shouldExcludeFromGrouping returns true if the path should be excluded from detailed metrics
func shouldExcludeFromGrouping(path string) bool {
	return excludedPaths[path]
}

// RecordRequest logs a request and updates metrics
func (m *Metrics) RecordRequest(path, ip, userAgent string) {
	m.totalRequests.Add(1)

	ip = stripPort(ip)

	// Track endpoint-specific counts
	switch path {
	case "/":
		m.webUIRequests.Add(1)
	case "/api/schedule":
		m.apiRequests.Add(1)
	case "/health":
		m.healthRequests.Add(1)
	}

	// Skip grouping for automated browser/crawler requests
	if shouldExcludeFromGrouping(path) {
		return
	}

	// Track unique IPs
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	m.uniqueIPs[ip] = now

	// Group requests by path + IP + user agent
	groupKey := path + "|" + ip + "|" + userAgent

	if group, exists := m.groupedRequests[groupKey]; exists {
		group.Count++
		group.LastSeen = now
	} else {
		m.groupedRequests[groupKey] = &RequestGroup{
			Path:      path,
			IP:        ip,
			UserAgent: userAgent,
			Count:     1,
			FirstSeen: now,
			LastSeen:  now,
			groupKey:  groupKey,
		}
	}

	cutoff := now.Add(-24 * time.Hour)

	// Clean old unique IPs
	for ip, lastSeen := range m.uniqueIPs {
		if lastSeen.Before(cutoff) {
			delete(m.uniqueIPs, ip)
		}
	}

	// Clean old requests (keep last 24 hours)
	for key, group := range m.groupedRequests {
		if group.LastSeen.Before(cutoff) {
			delete(m.groupedRequests, key)
		}
	}

	// Clean old requests (keep 1000 most recent groups)
	if len(m.groupedRequests) > 1000 {
		groups := make([]*RequestGroup, 0, len(m.groupedRequests))
		for _, group := range m.groupedRequests {
			groups = append(groups, group)
		}

		sort.Slice(groups, func(i, j int) bool {
			return groups[i].LastSeen.Before(groups[j].LastSeen)
		})

		toRemove := len(groups) - 1000
		for i := 0; i < toRemove; i++ {
			delete(m.groupedRequests, groups[i].groupKey)
		}
	}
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

	return map[string]interface{}{
		"uptime_seconds":         int64(uptime.Seconds()),
		"uptime_human":           uptime.Round(time.Second).String(),
		"total_requests":         m.totalRequests.Load(),
		"web_ui_requests":        m.webUIRequests.Load(),
		"api_requests":           m.apiRequests.Load(),
		"health_requests":        m.healthRequests.Load(),
		"unique_ips_24h":         uniqueIPCount,
		"unique_patterns_24h":    len(m.groupedRequests),
		"schedule_fetch_success": m.scheduleSuccess.Load(),
		"schedule_fetch_failed":  m.scheduleFailed.Load(),
		"last_schedule_fetch":    m.lastScheduleFetch.Format(time.RFC3339),
		"requests_per_hour_avg":  float64(m.totalRequests.Load()) / uptime.Hours(),
	}
}

// GetRecentRequests returns grouped request logs sorted by most recent activity
func (m *Metrics) GetRecentRequests(limit int) []*RequestGroup {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Convert map to slice for sorting
	groups := make([]*RequestGroup, 0, len(m.groupedRequests))
	for _, group := range m.groupedRequests {
		groups = append(groups, group)
	}

	sort.Slice(groups, func(i, j int) bool {
		return groups[i].LastSeen.After(groups[j].LastSeen)
	})

	if limit > 0 && limit < len(groups) {
		groups = groups[:limit]
	}

	return groups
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
