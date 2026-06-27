package models

// EnergyLabel represents the energy performance of a building
type EnergyLabel struct {
	BAG_ID            string `json:"bag_id"`
	Label             string `json:"label"` // A, B, C, D, E, F, G
	Rating            float64 `json:"rating"`
	IssueDate         string `json:"issue_date"`
	ExpiryDate        string `json:"expiry_date"`
	EnergyConsumption float64 `json:"energy_consumption"` // kWh/m²/year
	Renewable         float64 `json:"renewable"`          // percentage
}
