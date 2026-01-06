package latency

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"sync"
	"time"
)

// ========== DATA MODELS ==========
type CountryCoordinate struct {
	CountryCode string  `json:"country_code"`
	CountryName string  `json:"country_name"`
	Latitude    float64 `json:"lat"`
	Longitude   float64 `json:"lng"`
}

type LatencyEstimate struct {
	FromCountry      string    `json:"from_country"`
	ToCountry        string    `json:"to_country"`
	DistanceKm       float64   `json:"distance_km"`
	EstimatedLatency int       `json:"estimated_latency_ms"`
	CalculationTime  time.Time `json:"calculation_time"`
}

// ========== CONFIGURATION ==========
type Config struct {
	// Speed of light in fiber optic (km/ms)
	SpeedOfLightFiber float64
	// Fixed overhead for routing (ms)
	RoutingOverhead float64
	// Minimum possible latency (ms)
	MinimumLatency float64
	// Cache TTL for calculated latencies
	CacheTTL time.Duration
}

var DefaultConfig = Config{
	SpeedOfLightFiber: 200.0,          // 200 km/ms
	RoutingOverhead:   25.0,           // 25 ms fixed overhead
	MinimumLatency:    10.0,           // 10 ms minimum
	CacheTTL:          24 * time.Hour, // Cache for 24 hours
}

// ========== LATENCY SERVICE ==========
type LatencyService struct {
	config         Config
	coordinates    map[string]CountryCoordinate
	cache          map[string]LatencyEstimate
	cacheMutex     sync.RWMutex
	lastCacheClean time.Time
}

// ========== CONSTRUCTOR ==========
func NewService(config ...Config) *LatencyService {
	cfg := DefaultConfig
	if len(config) > 0 {
		cfg = config[0]
	}

	service := &LatencyService{
		config:         cfg,
		coordinates:    make(map[string]CountryCoordinate),
		cache:          make(map[string]LatencyEstimate),
		lastCacheClean: time.Now(),
	}

	// Load built-in country coordinates
	service.loadBuiltinCoordinates()

	// Start cache cleanup goroutine
	go service.cacheCleaner()

	return service
}

// ========== CORE LATENCY CALCULATION ==========
func (s *LatencyService) GetLatency(fromCountryCode, toCountryCode string) (int, error) {
	// Check cache first
	cacheKey := fmt.Sprintf("%s:%s", fromCountryCode, toCountryCode)

	s.cacheMutex.RLock()
	if cached, found := s.cache[cacheKey]; found {
		if time.Since(cached.CalculationTime) < s.config.CacheTTL {
			s.cacheMutex.RUnlock()
			return cached.EstimatedLatency, nil
		}
	}
	s.cacheMutex.RUnlock()

	// Get coordinates
	fromCoord, ok1 := s.coordinates[fromCountryCode]
	toCoord, ok2 := s.coordinates[toCountryCode]

	if !ok1 {
		return 0, fmt.Errorf("country code not found: %s", fromCountryCode)
	}
	if !ok2 {
		return 0, fmt.Errorf("country code not found: %s", toCountryCode)
	}

	// Calculate distance
	distanceKm := s.calculateDistance(
		fromCoord.Latitude, fromCoord.Longitude,
		toCoord.Latitude, toCoord.Longitude,
	)

	// Calculate latency
	latencyMs := s.estimateLatencyFromDistance(distanceKm)

	// Create and cache the result
	estimate := LatencyEstimate{
		FromCountry:      fromCountryCode,
		ToCountry:        toCountryCode,
		DistanceKm:       distanceKm,
		EstimatedLatency: latencyMs,
		CalculationTime:  time.Now(),
	}

	s.cacheMutex.Lock()
	s.cache[cacheKey] = estimate
	s.cacheMutex.Unlock()

	return latencyMs, nil
}

// ========== BATCH PROCESSING ==========
func (s *LatencyService) GetLatencyMatrix(countryCodes []string) (map[string]map[string]int, error) {
	matrix := make(map[string]map[string]int)

	for _, fromCode := range countryCodes {
		matrix[fromCode] = make(map[string]int)
		for _, toCode := range countryCodes {
			latency, err := s.GetLatency(fromCode, toCode)
			if err != nil {
				return nil, err
			}
			matrix[fromCode][toCode] = latency
		}
	}

	return matrix, nil
}

// ========== DISTANCE CALCULATION (Haversine formula) ==========
func (s *LatencyService) calculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371.0 // Earth's radius in kilometers

	// Convert to radians
	lat1Rad := lat1 * math.Pi / 180
	lon1Rad := lon1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	lon2Rad := lon2 * math.Pi / 180

	// Differences
	dLat := lat2Rad - lat1Rad
	dLon := lon2Rad - lon1Rad

	// Haversine formula
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}

// ========== LATENCY ESTIMATION FROM DISTANCE ==========
func (s *LatencyService) estimateLatencyFromDistance(distanceKm float64) int {
	// Calculate baseline latency (speed of light in fiber)
	baselineMs := distanceKm / s.config.SpeedOfLightFiber

	// Add routing overhead
	totalMs := baselineMs + s.config.RoutingOverhead

	// Apply minimum latency constraint
	if totalMs < s.config.MinimumLatency {
		totalMs = s.config.MinimumLatency
	}

	// Add random variance (±10%) to simulate real network conditions
	variance := 1.0 + (randFloat()*0.2 - 0.1) // ±10%
	totalMs *= variance

	return int(math.Round(totalMs))
}

// ========== COORDINATE MANAGEMENT ==========
func (s *LatencyService) AddCoordinate(countryCode, countryName string, lat, lng float64) {
	s.coordinates[countryCode] = CountryCoordinate{
		CountryCode: countryCode,
		CountryName: countryName,
		Latitude:    lat,
		Longitude:   lng,
	}
}

func (s *LatencyService) LoadCoordinatesFromJSON(filepath string) error {
	file, err := os.Open(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	bytes, err := io.ReadAll(file)
	if err != nil {
		return err
	}

	var coordinates []CountryCoordinate
	if err := json.Unmarshal(bytes, &coordinates); err != nil {
		return err
	}

	for _, coord := range coordinates {
		s.coordinates[coord.CountryCode] = coord
	}

	return nil
}

func (s *LatencyService) LoadCoordinatesFromURL(url string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	bytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var coordinates []CountryCoordinate
	if err := json.Unmarshal(bytes, &coordinates); err != nil {
		return err
	}

	for _, coord := range coordinates {
		s.coordinates[coord.CountryCode] = coord
	}

	return nil
}

// ========== CACHE MANAGEMENT ==========
func (s *LatencyService) cacheCleaner() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		s.cleanExpiredCache()
	}
}

func (s *LatencyService) cleanExpiredCache() {
	s.cacheMutex.Lock()
	defer s.cacheMutex.Unlock()

	now := time.Now()
	for key, estimate := range s.cache {
		if now.Sub(estimate.CalculationTime) > s.config.CacheTTL {
			delete(s.cache, key)
		}
	}
	s.lastCacheClean = now
}

func (s *LatencyService) ClearCache() {
	s.cacheMutex.Lock()
	defer s.cacheMutex.Unlock()
	s.cache = make(map[string]LatencyEstimate)
}

// ========== BUILT-IN COORDINATES ==========
func (s *LatencyService) loadBuiltinCoordinates() {
	// Core set of country coordinates (you can expand this)
	builtinCoords := map[string]CountryCoordinate{
		"US": {"US", "United States", 39.8283, -98.5795},
		"DE": {"DE", "Germany", 51.1657, 10.4515},
		"IN": {"IN", "India", 20.5937, 78.9629},
		"JP": {"JP", "Japan", 36.2048, 138.2529},
		"FR": {"FR", "France", 46.2276, 2.2137},
		"BR": {"BR", "Brazil", -14.2350, -51.9253},
		"CA": {"CA", "Canada", 56.1304, -106.3468},
		"UK": {"UK", "United Kingdom", 55.3781, -3.4360},
		"AU": {"AU", "Australia", -25.2744, 133.7751},
		"SG": {"SG", "Singapore", 1.3521, 103.8198},
		"KR": {"KR", "South Korea", 35.9078, 127.7669},
		"CN": {"CN", "China", 35.8617, 104.1954},
		"RU": {"RU", "Russia", 61.5240, 105.3188},
		"ZA": {"ZA", "South Africa", -30.5595, 22.9375},
		"MX": {"MX", "Mexico", 23.6345, -102.5528},
		"NL": {"NL", "Netherlands", 52.1326, 5.2913},
		"SE": {"SE", "Sweden", 60.1282, 18.6435},
		"NO": {"NO", "Norway", 60.4720, 8.4689},
		"FI": {"FI", "Finland", 61.9241, 25.7482},
		"PL": {"PL", "Poland", 51.9194, 19.1451},
		"IT": {"IT", "Italy", 41.8719, 12.5674},
		"ES": {"ES", "Spain", 40.4637, -3.7492},
		"TR": {"TR", "Turkey", 38.9637, 35.2433},
		"SA": {"SA", "Saudi Arabia", 23.8859, 45.0792},
		"AE": {"AE", "United Arab Emirates", 23.4241, 53.8478},
		"IL": {"IL", "Israel", 31.0461, 34.8516},
		"EG": {"EG", "Egypt", 26.8206, 30.8025},
		"KE": {"KE", "Kenya", -0.0236, 37.9062},
		"NG": {"NG", "Nigeria", 9.0820, 8.6753},
	}

	for code, coord := range builtinCoords {
		s.coordinates[code] = coord
	}
}

// ========== HELPER FUNCTIONS ==========
func randFloat() float64 {
	return float64(time.Now().UnixNano()%1000) / 1000.0
}

// ========== PUBLIC API ==========
func (s *LatencyService) GetCountryList() []string {
	var countries []string
	for code := range s.coordinates {
		countries = append(countries, code)
	}
	return countries
}

func (s *LatencyService) HasCountry(countryCode string) bool {
	_, exists := s.coordinates[countryCode]
	return exists
}
