package main

import (
	"fmt"
	"testing"
	"time"
)

func TestStripPort(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "IPv4 with port",
			input:    "192.168.1.100:8080",
			expected: "192.168.1.100",
		},
		{
			name:     "IPv4 without port",
			input:    "192.168.1.100",
			expected: "192.168.1.100",
		},
		{
			name:     "IPv4 with high port",
			input:    "91.201.234.26:54321",
			expected: "91.201.234.26",
		},
		{
			name:     "IPv4 localhost with port",
			input:    "127.0.0.1:48232",
			expected: "127.0.0.1",
		},
		{
			name:     "IPv6 loopback",
			input:    "::1",
			expected: "::1",
		},
		{
			name:     "IPv6 with brackets and port",
			input:    "[::1]:8080",
			expected: "::1",
		},
		{
			name:     "IPv6 full address",
			input:    "fe80::1",
			expected: "fe80::1",
		},
		{
			name:     "IPv6 full address with brackets and port",
			input:    "[fe80::1]:8080",
			expected: "fe80::1",
		},
		{
			name:     "IPv6 with zone and port",
			input:    "[fe80::1%eth0]:8080",
			expected: "fe80::1%eth0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := stripPort(tt.input)
			if result != tt.expected {
				t.Errorf("stripPort(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestMetricsGrouping(t *testing.T) {
	m := NewMetrics()

	// Record same request multiple times
	m.RecordRequest("/api/schedule", "192.168.1.100:12345", "HomeAssistant/2025.11.2")
	m.RecordRequest("/api/schedule", "192.168.1.100:54321", "HomeAssistant/2025.11.2") // Different port, same IP
	m.RecordRequest("/api/schedule", "192.168.1.100", "HomeAssistant/2025.11.2")       // No port

	// All three should be grouped together
	requests := m.GetRecentRequests(100)
	if len(requests) != 1 {
		t.Errorf("Expected 1 grouped request, got %d", len(requests))
	}

	if len(requests) > 0 {
		group := requests[0]
		if group.Count != 3 {
			t.Errorf("Expected count=3, got %d", group.Count)
		}
		if group.IP != "192.168.1.100" {
			t.Errorf("Expected IP without port '192.168.1.100', got %q", group.IP)
		}
		if group.Path != "/api/schedule" {
			t.Errorf("Expected path '/api/schedule', got %q", group.Path)
		}
		if group.UserAgent != "HomeAssistant/2025.11.2" {
			t.Errorf("Expected user agent 'HomeAssistant/2025.11.2', got %q", group.UserAgent)
		}
	}
}

func TestMetricsDifferentGroups(t *testing.T) {
	m := NewMetrics()

	// Record different request types
	m.RecordRequest("/", "192.168.1.100:12345", "Mozilla/5.0")
	m.RecordRequest("/api/schedule", "192.168.1.100:54321", "HomeAssistant/2025.11.2")
	m.RecordRequest("/health", "127.0.0.1:48232", "Wget")

	// Should have 3 different groups
	requests := m.GetRecentRequests(100)
	if len(requests) != 3 {
		t.Errorf("Expected 3 different groups, got %d", len(requests))
	}

	// Verify each has count of 1
	for _, group := range requests {
		if group.Count != 1 {
			t.Errorf("Expected count=1 for group %s, got %d", group.Path, group.Count)
		}
	}
}

func TestMetricsRecentSorting(t *testing.T) {
	m := NewMetrics()

	// Record requests with small delays
	m.RecordRequest("/first", "192.168.1.1", "Test")
	time.Sleep(10 * time.Millisecond)
	m.RecordRequest("/second", "192.168.1.2", "Test")
	time.Sleep(10 * time.Millisecond)
	m.RecordRequest("/third", "192.168.1.3", "Test")

	// Get recent requests - should be sorted by most recent first
	requests := m.GetRecentRequests(100)
	if len(requests) != 3 {
		t.Fatalf("Expected 3 requests, got %d", len(requests))
	}

	// Most recent should be first
	if requests[0].Path != "/third" {
		t.Errorf("Expected most recent to be '/third', got %q", requests[0].Path)
	}
	if requests[1].Path != "/second" {
		t.Errorf("Expected second most recent to be '/second', got %q", requests[1].Path)
	}
	if requests[2].Path != "/first" {
		t.Errorf("Expected oldest to be '/first', got %q", requests[2].Path)
	}
}

func TestMetricsLimit(t *testing.T) {
	m := NewMetrics()

	// Record 10 different requests
	for i := 0; i < 10; i++ {
		m.RecordRequest("/test", "192.168.1."+string(rune('0'+i)), "Test")
		time.Sleep(1 * time.Millisecond)
	}

	// Request only top 5
	requests := m.GetRecentRequests(5)
	if len(requests) != 5 {
		t.Errorf("Expected 5 requests with limit, got %d", len(requests))
	}

	// Should be the 5 most recent (IPs ending in 9, 8, 7, 6, 5)
	expectedLastDigit := []rune{'9', '8', '7', '6', '5'}
	for i, group := range requests {
		expectedIP := "192.168.1." + string(expectedLastDigit[i])
		if group.IP != expectedIP {
			t.Errorf("Expected IP %q at position %d, got %q", expectedIP, i, group.IP)
		}
	}
}

func TestMetricsUniqueIPs(t *testing.T) {
	m := NewMetrics()

	// Record requests from same IP with different ports
	m.RecordRequest("/api/schedule", "192.168.1.100:12345", "Test")
	m.RecordRequest("/api/schedule", "192.168.1.100:54321", "Test")
	m.RecordRequest("/api/schedule", "192.168.1.100", "Test")

	// Record from different IP
	m.RecordRequest("/", "192.168.1.101:8080", "Test")

	stats := m.GetStats()
	uniqueIPs := stats["unique_ips_24h"].(int)

	// Should count as 2 unique IPs (ports stripped)
	if uniqueIPs != 2 {
		t.Errorf("Expected 2 unique IPs, got %d", uniqueIPs)
	}
}

func TestExcludedPathsNotGrouped(t *testing.T) {
	m := NewMetrics()

	// Record normal requests
	m.RecordRequest("/", "192.168.1.100", "Mozilla/5.0")
	m.RecordRequest("/api/schedule", "192.168.1.100", "Mozilla/5.0")

	// Record excluded paths (should not create groups)
	m.RecordRequest("/favicon.ico", "192.168.1.100", "Mozilla/5.0")
	m.RecordRequest("/favicon.ico", "192.168.1.100", "Mozilla/5.0")
	m.RecordRequest("/favicon.ico", "192.168.1.100", "Mozilla/5.0")
	m.RecordRequest("/robots.txt", "192.168.1.100", "Googlebot")
	m.RecordRequest("/apple-touch-icon.png", "192.168.1.100", "Safari")
	m.RecordRequest("/.well-known/appspecific/com.chrome.devtools.json", "192.168.1.100", "Chrome/142.0")

	stats := m.GetStats()

	// Total requests should include everything: 2 normal + 6 excluded = 8
	totalRequests := stats["total_requests"].(int64)
	if totalRequests != 8 {
		t.Errorf("Expected 8 total requests, got %d", totalRequests)
	}

	// But grouped requests should only have 2 patterns (/, /api/schedule)
	// All other paths should be excluded
	requests := m.GetRecentRequests(100)
	if len(requests) != 2 {
		t.Errorf("Expected 2 grouped requests (excluded automated paths), got %d", len(requests))
	}

	// Verify the excluded paths are not in the groups
	excludedPaths := []string{
		"/favicon.ico",
		"/robots.txt",
		"/apple-touch-icon.png",
		"/.well-known/appspecific/com.chrome.devtools.json",
	}
	for _, group := range requests {
		for _, excluded := range excludedPaths {
			if group.Path == excluded {
				t.Errorf("Excluded path %s should not appear in grouped requests", group.Path)
			}
		}
	}
}

func TestShouldExcludeFromGrouping(t *testing.T) {
	tests := []struct {
		path     string
		excluded bool
	}{
		{"/", false},
		{"/api/schedule", false},
		{"/health", false},
		{"/favicon.ico", true},
		{"/robots.txt", true},
		{"/apple-touch-icon.png", true},
		{"/apple-touch-icon-precomposed.png", true},
		{"/.well-known/appspecific/com.chrome.devtools.json", true},
		{"/metrics", false},
		{"/some/random/path", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			result := shouldExcludeFromGrouping(tt.path)
			if result != tt.excluded {
				t.Errorf("shouldExcludeFromGrouping(%q) = %v, want %v", tt.path, result, tt.excluded)
			}
		})
	}
}

func TestMetricsCountBasedCleanup(t *testing.T) {
	m := NewMetrics()

	// Create more than 1000 unique request patterns
	for i := 0; i < 1200; i++ {
		// Each iteration creates a unique pattern (different user agent)
		userAgent := fmt.Sprintf("TestAgent-%d", i)
		m.RecordRequest("/test", "192.168.1.1", userAgent)
		time.Sleep(1 * time.Microsecond) // Ensure different timestamps
	}

	// Should have trimmed down to 1000
	requests := m.GetRecentRequests(10000) // Request all
	if len(requests) != 1000 {
		t.Errorf("Expected 1000 groups after cleanup, got %d", len(requests))
	}

	// Verify we kept the most recent ones (sorted by LastSeen, most recent first)
	// The oldest 200 should have been removed (0-199)
	// The newest 1000 should remain (200-1199)
	if len(requests) > 0 {
		mostRecent := requests[0].UserAgent
		// Should be TestAgent-1199 (the last one created)
		if mostRecent != "TestAgent-1199" {
			t.Errorf("Expected most recent to be TestAgent-1199, got %s", mostRecent)
		}

		oldest := requests[len(requests)-1].UserAgent
		// Should be TestAgent-200 (200th request, since 0-199 were removed)
		if oldest != "TestAgent-200" {
			t.Errorf("Expected oldest retained to be TestAgent-200, got %s", oldest)
		}
	}
}
