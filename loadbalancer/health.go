package loadbalancer

import (
	"log"
	"net/http"
	"time"
)

// HealthCheck performs health checks on all backends
func (lb *LoadBalancer) HealthCheck() {
	for _, backend := range lb.Backends {
		go lb.checkBackendHealth(backend)
	}
}

// checkBackendHealth checks the health of a single backend
func (lb *LoadBalancer) checkBackendHealth(backend *Backend) {
	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Get(backend.URL.String() + lb.HealthCheckPath)

	wasAlive := backend.IsAlive()

	if err != nil || resp == nil || resp.StatusCode != http.StatusOK {
		backend.SetAlive(false)
		if wasAlive {
			log.Printf("❌ Backend %s is DOWN", backend.URL)
		}
	} else {
		backend.SetAlive(true)
		if !wasAlive {
			log.Printf("✅ Backend %s is UP", backend.URL)
		}
	}

	if resp != nil {
		resp.Body.Close()
	}
}

// StartHealthCheck starts the periodic health check
func (lb *LoadBalancer) StartHealthCheck(interval int) {
	go func() {
		ticker := time.NewTicker(time.Duration(interval) * time.Second)
		for range ticker.C {
			lb.HealthCheck()
		}
	}()
}
