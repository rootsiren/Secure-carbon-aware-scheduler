package live

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"secure_carbon_aware_scheduler/internal/models"
	"time"
)

type LiveService struct {
	apiURL    string
	apiKey    string
	client    *http.Client
	cache     map[string]models.CarbonIntensity
	cacheTime time.Time
}

func NewLiveService() *LiveService {
	return &LiveService{
		apiURL: "https://api.electricitymap.org/v3/carbon-intensity/latest",
		apiKey: "Bj88FBKn7PrwAiOeJazL", // Replace with your actual API key
		client: &http.Client{Timeout: 10 * time.Second},
		cache:  make(map[string]models.CarbonIntensity),
	}
}

func (l *LiveService) GetCurrentIntensity(region string) models.CarbonIntensity {
	fmt.Printf("\n🔍 DEBUG: GetCurrentIntensity for '%s'\n", region)

	// Check cache first (cache for 5 minutes)
	if cached, exists := l.cache[region]; exists && time.Since(l.cacheTime) < 5*time.Minute {
		fmt.Printf("✅ Using cached data for %s\n", region)
		return cached
	}

	// Only California has live data
	if region == "California" {
		fmt.Printf("🌐 Attempting live API call for California...\n")
		fmt.Printf("🔑 API Key: %s...\n", l.apiKey[:8]) // Show first 8 chars

		intensity, err := l.fetchFromRealAPI(region)
		if err != nil {
			fmt.Printf("❌ API failed for %s: %v\n", region, err)
			intensity = l.getSimulatedLiveIntensity(region)
			intensity.IsLive = false // Mark as simulated due to failure
		} else {
			fmt.Printf("✅ API success! Got %d gCO2/kWh\n", intensity.Intensity)
			intensity.IsLive = true
		}

		// Cache the result
		intensity.Timestamp = time.Now()
		l.cache[region] = intensity
		l.cacheTime = time.Now()

		return intensity
	}

	// For other regions, return simulated data
	fmt.Printf("📊 Using simulated data for %s\n", region)
	return l.getSimulatedLiveIntensity(region)
}

func (l *LiveService) fetchFromRealAPI(region string) (models.CarbonIntensity, error) {
	zoneCode := l.mapRegionToZoneCode(region)
	if zoneCode == "" {
		return models.CarbonIntensity{}, fmt.Errorf("region %s not mapped to zone code", region)
	}

	url := fmt.Sprintf("%s?zone=%s", l.apiURL, zoneCode)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return models.CarbonIntensity{}, err
	}

	// Add API key header
	if l.apiKey != "" {
		req.Header.Add("auth-token", l.apiKey)
	} else {
		return models.CarbonIntensity{}, fmt.Errorf("API key not configured")
	}

	// Make request
	resp, err := l.client.Do(req)
	if err != nil {
		return models.CarbonIntensity{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return models.CarbonIntensity{}, fmt.Errorf("API returned %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var apiResponse struct {
		Zone    string  `json:"zone"`
		Carbon  float64 `json:"carbonIntensity"`
		Updated string  `json:"updatedAt"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return models.CarbonIntensity{}, err
	}

	// Parse timestamp
	updatedTime, err := time.Parse(time.RFC3339, apiResponse.Updated)
	if err != nil {
		updatedTime = time.Now()
	}

	return models.CarbonIntensity{
		Region:    region,
		Timestamp: updatedTime,
		Intensity: int(apiResponse.Carbon),
		IsLive:    true,
	}, nil
}

func (l *LiveService) mapRegionToZoneCode(region string) string {
	zoneMap := map[string]string{
		"California": "US-CAL-CISO", // California zone code
		"Denmark":    "DK",
		"Germany":    "DE",
		"France":     "FR",
		"Norway":     "NO",
		"Sweden":     "SE",
		// Add more mappings as needed
	}
	return zoneMap[region]
}

func (l *LiveService) getSimulatedLiveIntensity(region string) models.CarbonIntensity {
	// Return simulated data for non-California regions
	baseIntensity := l.getBaseIntensity(region)
	now := time.Now()

	return models.CarbonIntensity{
		Region:    region,
		Timestamp: now,
		Intensity: baseIntensity,
		IsLive:    region == "California", // Only California is truly live
	}
}

func (l *LiveService) getBaseIntensity(region string) int {
	// Use realistic base intensities
	switch region {
	case "California":
		return 200 // Typical California carbon intensity
	case "Denmark":
		return 126
	case "Norway":
		return 27
	case "Sweden":
		return 31
	case "France":
		return 40
	case "Switzerland":
		return 44
	case "Finland":
		return 86
	case "Austria":
		return 104
	case "UK_National":
		return 128
	case "Belgium":
		return 135
	case "Slovakia":
		return 144
	case "Portugal":
		return 153
	case "Spain":
		return 199
	case "Croatia":
		return 243
	case "Slovenia":
		return 244
	case "Italy":
		return 262
	case "Hungary":
		return 276
	case "Romania":
		return 342
	case "Germany":
		return 354
	case "Ireland":
		return 376
	case "Netherlands":
		return 420
	case "Czech Republic":
		return 497
	case "Bulgaria":
		return 531
	case "Greece":
		return 608
	case "Poland":
		return 719
	default:
		return 300
	}
}

func (l *LiveService) GetCacheStats() map[string]interface{} {
	return map[string]interface{}{
		"cached_regions": len(l.cache),
		"cache_time":     l.cacheTime,
		"cache_age_sec":  time.Since(l.cacheTime).Seconds(),
	}
}

// SetAPIKey allows setting API key after initialization
func (l *LiveService) SetAPIKey(apiKey string) {
	l.apiKey = apiKey
}
