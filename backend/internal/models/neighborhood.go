package models

// NeighborhoodStats represents statistics for a neighborhood
type NeighborhoodStats struct {
	Postcode              string  `json:"postcode"`
	City                  string  `json:"city"`
	Population            int     `json:"population"`
	AverageIncome         float64 `json:"average_income"`
	UnemploymentRate      float64 `json:"unemployment_rate"`
	GreenSpacePercentage  float64 `json:"green_space_percentage"`
	AverageHousePrice     float64 `json:"average_house_price"`
	AverageHouseAge       int     `json:"average_house_age"`
	Sustainability        string  `json:"sustainability"` // High, Medium, Low
}

// NeighborhoodResponse wraps neighborhood data
type NeighborhoodResponse struct {
	Stats      NeighborhoodStats `json:"stats"`
	Amenities  []Amenity         `json:"amenities"`
	EcoFactors EcoFactors        `json:"eco_factors"`
}

// Amenity represents nearby points of interest
type Amenity struct {
	Name     string  `json:"name"`
	Type     string  `json:"type"`
	Distance float64 `json:"distance"` // in meters
}

// EcoFactors represents environmental metrics
type EcoFactors struct {
	AirQuality        string  `json:"air_quality"`
	NoiseLevel        string  `json:"noise_level"`
	GreenCover        float64 `json:"green_cover"` // percentage
	CarbonFootprint   string  `json:"carbon_footprint"`
}
