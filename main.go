package main

import (
	"log"

	"gin-loadbalancer/loadbalancer"
)

func main() {
	// Configuration
	config := struct {
		port                string
		backends            []string
		healthCheckPath     string
		healthCheckInterval int
	}{
		port: "8080",
		backends: []string{
			"http://localhost:8081",
			"http://localhost:8082",
			"http://localhost:8083",
		},
		healthCheckPath:     "/health",
		healthCheckInterval: 10, // seconds
	}

	// Create load balancer
	lb := loadbalancer.NewLoadBalancer(
		config.port,
		config.backends,
		config.healthCheckPath,
	)

	// Setup routes
	lb.SetupRoutes()

	// Start health checks
	lb.StartHealthCheck(config.healthCheckInterval)

	// Initial health check
	lb.HealthCheck()

	// Start load balancer
	if err := lb.Start(); err != nil {
		log.Fatal("Failed to start load balancer:", err)
	}
}
