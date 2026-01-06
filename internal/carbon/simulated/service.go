package simulated

import (
	"encoding/csv"
	"fmt"
	"os"
	"secure_carbon_aware_scheduler/internal/models"
	"strconv"
	"strings"
	"time"
)

type SimulatedService struct {
	historicalData map[string][]models.CarbonIntensity
}

func NewSimulatedService() *SimulatedService {
	return &SimulatedService{
		historicalData: make(map[string][]models.CarbonIntensity),
	}
}

func (s *SimulatedService) InitializeSampleData() {
	// Try to load from CSV first
	if err := s.LoadFromCSV(); err != nil {
		fmt.Printf("⚠️ CSV loading failed: %v. Using sample data instead.\n", err)
		s.initializeFallbackData()
	}
}

func (s *SimulatedService) LoadFromCSV() error {
	file, err := os.Open("data/carbon/power_sector_dataset.csv")
	if err != nil {
		return fmt.Errorf("failed to open CSV: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("failed to read CSV: %v", err)
	}

	if len(records) == 0 {
		return fmt.Errorf("CSV file is empty")
	}

	fmt.Printf("📊 CSV has %d rows\n", len(records))
	fmt.Printf("🔍 First row sample: %v\n", records[0])

	// Your CSV format: timestamp, intensity, country, country, type, pattern
	// Columns: 0=timestamp, 1=intensity, 2=country, 3=country, 4=type, 5=pattern
	timestampCol, intensityCol, regionCol := 0, 1, 2

	loadedCount := 0
	for i := 0; i < len(records); i++ {
		record := records[i]
		if len(record) < 6 {
			fmt.Printf("⚠️ Skipping row %d: only %d columns (need 6)\n", i, len(record))
			continue
		}

		region := strings.TrimSpace(record[regionCol])
		timestampStr := strings.TrimSpace(record[timestampCol])
		intensityStr := strings.TrimSpace(record[intensityCol])

		// Skip empty rows
		if region == "" || timestampStr == "" || intensityStr == "" {
			continue
		}

		// Parse intensity (it's a float in your data)
		intensityFloat, err := strconv.ParseFloat(intensityStr, 64)
		if err != nil {
			fmt.Printf("⚠️ Invalid intensity '%s' in row %d: %v\n", intensityStr, i, err)
			continue
		}
		intensity := int(intensityFloat) // Convert to int

		// Parse timestamp - your format: "2025-01-11 04:09:25.417946+00:00"
		var timestamp time.Time
		timestamp, err = time.Parse("2006-01-02 15:04:05.999999999-07:00", timestampStr)
		if err != nil {
			timestamp, err = time.Parse("2006-01-02 15:04:05.999999999Z07:00", timestampStr)
			if err != nil {
				timestamp, err = time.Parse(time.RFC3339, timestampStr)
				if err != nil {
					fmt.Printf("⚠️ Could not parse timestamp '%s' in row %d: %v\n", timestampStr, i, err)
					continue
				}
			}
		}

		carbonData := models.CarbonIntensity{
			Region:    region,
			Timestamp: timestamp,
			Intensity: intensity,
			IsLive:    false,
		}

		s.historicalData[region] = append(s.historicalData[region], carbonData)
		loadedCount++

		// Show first few samples
		if loadedCount <= 5 {
			fmt.Printf("✅ Sample data: %s - %d gCO2/kWh at %s\n",
				region, intensity, timestamp.Format("2006-01-02 15:04"))
		}
	}

	fmt.Printf("✅ Successfully loaded %d data points for %d regions from CSV\n",
		loadedCount, len(s.historicalData))

	// Print summary of loaded regions
	for region, data := range s.historicalData {
		fmt.Printf("   - %s: %d data points (latest: %d gCO2/kWh)\n",
			region, len(data), s.getLatestIntensity(data))
	}

	return nil
}

// Helper to get latest intensity from a region's data
func (s *SimulatedService) getLatestIntensity(data []models.CarbonIntensity) int {
	if len(data) == 0 {
		return 0
	}

	// Find the most recent timestamp
	latest := data[0]
	for _, item := range data {
		if item.Timestamp.After(latest.Timestamp) {
			latest = item
		}
	}
	return latest.Intensity
}

func (s *SimulatedService) initializeFallbackData() {
	fmt.Println("🔄 Using fallback sample data...")

	regions := []string{"Sweden", "Norway", "Finland", "Poland", "Czech Republic", "Austria", "Switzerland", "Belgium", "Portugal"}

	for _, region := range regions {
		var data []models.CarbonIntensity
		baseIntensity := s.getBaseIntensity(region)

		// Generate 30 days of historical data
		for i := 0; i < 30; i++ {
			date := time.Now().AddDate(0, 0, -i)
			// Add some realistic variation
			variation := (i % 15) - 7 // -7 to +7 variation
			intensity := baseIntensity + variation

			// Ensure reasonable bounds
			if intensity < 10 {
				intensity = 10
			}
			if intensity > 800 {
				intensity = 800
			}

			data = append(data, models.CarbonIntensity{
				Region:    region,
				Timestamp: date,
				Intensity: intensity,
				IsLive:    false,
			})
		}
		s.historicalData[region] = data
	}

	fmt.Printf("✅ Generated fallback data for %d regions\n", len(s.historicalData))
}

func (s *SimulatedService) GetCurrentIntensity(region string) models.CarbonIntensity {
	data, exists := s.historicalData[region]
	if !exists || len(data) == 0 {
		// Return default if region not found
		return models.CarbonIntensity{
			Region:    region,
			Timestamp: time.Now(),
			Intensity: 300,
			IsLive:    false,
		}
	}

	// Find the most recent data point
	latest := data[0]
	for _, item := range data {
		if item.Timestamp.After(latest.Timestamp) {
			latest = item
		}
	}

	// Return with current timestamp
	return models.CarbonIntensity{
		Region:    latest.Region,
		Timestamp: time.Now(),
		Intensity: latest.Intensity,
		IsLive:    false,
	}
}

func (s *SimulatedService) getBaseIntensity(region string) int {
	// Base intensities based on typical carbon intensities
	switch region {
	case "Sweden":
		return 40 // Very low (nuclear + hydro)
	case "Norway":
		return 30 // Very low (mostly hydro)
	case "Finland":
		return 90 // Low (nuclear + renewables)
	case "Poland":
		return 750 // High (coal dependent)
	case "Czech Republic":
		return 430 // High (coal)
	case "Austria":
		return 130 // Medium (hydro + renewables)
	case "Switzerland":
		return 45 // Low (hydro + nuclear)
	case "Belgium":
		return 140 // Medium
	case "Portugal":
		return 160 // Medium
	default:
		return 300 // Default
	}
}

// GetHistoricalData returns all historical data for a region
func (s *SimulatedService) GetHistoricalData(region string) []models.CarbonIntensity {
	return s.historicalData[region]
}

// GetAvailableRegions returns list of all regions with data
func (s *SimulatedService) GetAvailableRegions() []string {
	regions := make([]string, 0, len(s.historicalData))
	for region := range s.historicalData {
		regions = append(regions, region)
	}
	return regions
}
