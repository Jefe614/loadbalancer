package loadbalancer

import (
	"log"
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"

	"github.com/gin-gonic/gin"
)

// LoadBalancer represents the load balancer
type LoadBalancer struct {
	Port            string
	Backends        []*Backend
	current         uint64
	mux             sync.RWMutex
	HealthCheckPath string
	Engine          *gin.Engine
}

// NewLoadBalancer creates a new load balancer
func NewLoadBalancer(port string, backendURLs []string, healthCheckPath string) *LoadBalancer {
	backends := make([]*Backend, len(backendURLs))

	for i, urlStr := range backendURLs {
		parsedURL, err := url.Parse(urlStr)
		if err != nil {
			log.Fatal(err)
		}

		// Create reverse proxy
		proxy := httputil.NewSingleHostReverseProxy(parsedURL)

		backends[i] = NewBackend(parsedURL, proxy)
	}

	// Create Gin engine
	engine := gin.New()
	engine.Use(gin.Logger())
	engine.Use(gin.Recovery())

	return &LoadBalancer{
		Port:            port,
		Backends:        backends,
		HealthCheckPath: healthCheckPath,
		Engine:          engine,
	}
}

// NextIndex atomically returns the next index for round-robin
func (lb *LoadBalancer) NextIndex() int {
	return int(atomic.AddUint64(&lb.current, uint64(1)) % uint64(len(lb.Backends)))
}

// GetNextBackend returns the next alive backend
func (lb *LoadBalancer) GetNextBackend() *Backend {
	next := lb.NextIndex()

	// Start from next index and try to find an alive backend
	for i := 0; i < len(lb.Backends); i++ {
		idx := (next + i) % len(lb.Backends)
		if lb.Backends[idx].IsAlive() {
			return lb.Backends[idx]
		}
	}
	return nil
}

// SetupRoutes configures Gin routes
func (lb *LoadBalancer) SetupRoutes() {
	// Root path forwarding
	lb.Engine.Any("/", func(c *gin.Context) {
		backend := lb.GetNextBackend()

		if backend == nil {
			c.JSON(503, gin.H{
				"error": "No available backends",
			})
			return
		}

		log.Printf("➡️ Forwarding request to: %s", backend.URL)

		req := c.Request
		req.URL.Host = backend.URL.Host
		req.URL.Scheme = backend.URL.Scheme
		req.Host = backend.URL.Host

		backend.ReverseProxy.ServeHTTP(c.Writer, req)
	})

	// API path forwarding
	lb.Engine.Any("/api/*proxyPath", func(c *gin.Context) {
		backend := lb.GetNextBackend()

		if backend == nil {
			c.JSON(503, gin.H{
				"error": "No available backends",
			})
			return
		}

		log.Printf("➡️ Forwarding API request to: %s", backend.URL)

		req := c.Request
		req.URL.Host = backend.URL.Host
		req.URL.Scheme = backend.URL.Scheme
		req.Host = backend.URL.Host

		backend.ReverseProxy.ServeHTTP(c.Writer, req)
	})
	// Health check endpoint for load balancer itself
	lb.Engine.GET("/lb-health", func(c *gin.Context) {
		aliveCount := 0
		for _, backend := range lb.Backends {
			if backend.IsAlive() {
				aliveCount++
			}
		}

		c.JSON(200, gin.H{
			"status":         "healthy",
			"total_backends": len(lb.Backends),
			"alive_backends": aliveCount,
		})
	})

	// Stats endpoint
	lb.Engine.GET("/stats", func(c *gin.Context) {
		stats := make([]gin.H, len(lb.Backends))
		for i, backend := range lb.Backends {
			stats[i] = gin.H{
				"url":   backend.URL.String(),
				"alive": backend.IsAlive(),
			}
		}

		c.JSON(200, gin.H{
			"backends":      stats,
			"current_index": atomic.LoadUint64(&lb.current),
		})
	})
}

// Start starts the load balancer
func (lb *LoadBalancer) Start() error {
	log.Printf("🚀 Load balancer started on port %s", lb.Port)
	return lb.Engine.Run(":" + lb.Port)
}
