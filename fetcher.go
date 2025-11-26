package main

import (
	"context"
	"log"
	"sync"
	"time"
)

const (
	RefreshInterval    = 5 * time.Minute
	InitialRetryDelay  = 10 * time.Second
	MaxRetryDelay      = 5 * time.Minute
	RetryBackoffFactor = 2.0
)

// ScheduleFetcher manages periodic fetching of schedules
type ScheduleFetcher struct {
	mu       sync.RWMutex
	schedule *Schedule
	ctx      context.Context
	cancel   context.CancelFunc
	metrics  *Metrics
}

// NewScheduleFetcher creates a new schedule fetcher
func NewScheduleFetcher(metrics *Metrics) *ScheduleFetcher {
	ctx, cancel := context.WithCancel(context.Background())
	return &ScheduleFetcher{
		ctx:     ctx,
		cancel:  cancel,
		metrics: metrics,
	}
}

// Start begins the periodic fetches
func (sf *ScheduleFetcher) Start() {
	// Fetch immediately on startup
	sf.fetchWithRetry()

	go sf.periodicFetch()
}

// Stop stops the fetcher
func (sf *ScheduleFetcher) Stop() {
	sf.cancel()
}

// GetSchedule returns the current schedule (thread-safe)
func (sf *ScheduleFetcher) GetSchedule() *Schedule {
	sf.mu.RLock()
	defer sf.mu.RUnlock()
	return sf.schedule
}

// periodicFetch fetches data at regular intervals
func (sf *ScheduleFetcher) periodicFetch() {
	ticker := time.NewTicker(RefreshInterval)
	defer ticker.Stop()

	for {
		select {
		case <-sf.ctx.Done():
			return
		case <-ticker.C:
			sf.fetchWithRetry()
		}
	}
}

// fetchWithRetry fetches data with exponential backoff retries.
// Only retries on network/HTTP errors
func (sf *ScheduleFetcher) fetchWithRetry() {
	retryDelay := InitialRetryDelay

	for {
		select {
		case <-sf.ctx.Done():
			return
		default:
		}

		schedule, shouldRetry, err := FetchSchedule()
		if err != nil {
			// Track failure
			if sf.metrics != nil {
				sf.metrics.RecordScheduleFetch(false)
			}

			if shouldRetry {
				// Network/HTTP error - retry with backoff
				log.Printf("Error fetching schedule: %v (retrying in %v)", err, retryDelay)

				// Sleep with cancel context
				select {
				case <-sf.ctx.Done():
					return
				case <-time.After(retryDelay):
				}

				// Exponential backoff
				retryDelay = time.Duration(float64(retryDelay) * RetryBackoffFactor)
				if retryDelay > MaxRetryDelay {
					retryDelay = MaxRetryDelay
				}
				continue
			} else {
				// Parsing error or data issue - don't retry, just log and return
				log.Printf("Data issue (not retrying): %v", err)
				return
			}
		}

		// Success - update the schedule
		sf.mu.Lock()
		sf.schedule = schedule
		sf.mu.Unlock()

		// Track successful fetch
		if sf.metrics != nil {
			sf.metrics.RecordScheduleFetch(true)
		}

		log.Printf("Successfully fetched %d schedule(s) at %v", len(schedule.Schedules), schedule.FetchedAt.Format(time.RFC3339))
		return
	}
}
