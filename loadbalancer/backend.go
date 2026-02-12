package loadbalancer

import (
	"net/http/httputil"
	"net/url"
	"sync"
)

// Backend represents a backend server
type Backend struct {
	URL          *url.URL
	Alive        bool
	mux          sync.RWMutex
	ReverseProxy *httputil.ReverseProxy
}

// NewBackend creates a new backend instance
func NewBackend(url *url.URL, proxy *httputil.ReverseProxy) *Backend {
	return &Backend{
		URL:          url,
		Alive:        true,
		ReverseProxy: proxy,
	}
}

// SetAlive sets the alive status of the backend
func (b *Backend) SetAlive(alive bool) {
	b.mux.Lock()
	defer b.mux.Unlock()
	b.Alive = alive
}

// IsAlive returns the alive status of the backend
func (b *Backend) IsAlive() bool {
	b.mux.RLock()
	defer b.mux.RUnlock()
	return b.Alive
}
