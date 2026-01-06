package latency

import (
	"testing"
)

func TestLatencyService(t *testing.T) {
	service := NewService()

	// Test basic latency calculation
	latency, err := service.GetLatency("US", "DE")
	if err != nil {
		t.Fatalf("Failed to get latency: %v", err)
	}

	// US to Germany should be ~90-120ms
	if latency < 80 || latency > 150 {
		t.Errorf("Unexpected latency from US to DE: %dms", latency)
	}

	// Test cache
	latency2, _ := service.GetLatency("US", "DE")
	if latency != latency2 {
		t.Errorf("Cached latency mismatch: %d vs %d", latency, latency2)
	}

	// Test batch matrix
	countries := []string{"US", "DE", "FR"}
	matrix, err := service.GetLatencyMatrix(countries)
	if err != nil {
		t.Fatalf("Failed to get matrix: %v", err)
	}

	// Diagonal (same country) should be minimum latency
	if matrix["US"]["US"] > 30 {
		t.Errorf("Domestic US latency too high: %d", matrix["US"]["US"])
	}
}

func TestLatencyEstimation(t *testing.T) {
	service := NewService()

	// Test short distance
	latency := service.estimateLatencyFromDistance(100) // 100km
	if latency < 10 || latency > 50 {
		t.Errorf("Unexpected short distance latency: %d", latency)
	}

	// Test long distance
	latency = service.estimateLatencyFromDistance(10000) // 10,000km
	if latency < 70 || latency > 120 {
		t.Errorf("Unexpected long distance latency: %d", latency)
	}
}
