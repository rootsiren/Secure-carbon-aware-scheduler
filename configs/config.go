package config

type CarbonConfig struct {
	LiveAPIURL string `json:"live_api_url"`
	APIKey     string `json:"api_key"`
	CacheTTL   int    `json:"cache_ttl_minutes"`
}

func GetCarbonConfig() CarbonConfig {
	return CarbonConfig{
		LiveAPIURL: "https://api.electricitymap.org/v3/carbon-intensity/latest",
		APIKey:     "Bj88FBKn7PrwAiOeJazL", // Add your API key here
		CacheTTL:   5,                      // 5 minutes cache
	}
}
