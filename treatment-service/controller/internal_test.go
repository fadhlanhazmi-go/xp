package controller

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/caraml-dev/xp/treatment-service/config"
)

func TestHealthCheckGoroutineThreshold(t *testing.T) {
	// Park many goroutines, as blocked requests would under load.
	release := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-release
		}()
	}
	defer func() {
		close(release)
		wg.Wait()
	}()

	tests := map[string]struct {
		maxGoRoutines int
		expected      int
	}{
		"disabled when zero":      {maxGoRoutines: 0, expected: http.StatusOK},
		"fails when over limit":   {maxGoRoutines: 1, expected: http.StatusServiceUnavailable},
		"passes when under limit": {maxGoRoutines: 100000, expected: http.StatusOK},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := &config.Config{DeploymentConfig: config.DeploymentConfig{MaxGoRoutines: tt.maxGoRoutines}}
			controller := NewInternalController(nil, cfg)

			for _, path := range []string{"/health/live", "/health/ready"} {
				rec := httptest.NewRecorder()
				controller.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
				assert.Equal(t, tt.expected, rec.Code, path)
			}
		})
	}
}
