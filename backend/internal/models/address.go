package models

// Address represents a Dutch address from BAG
type Address struct {
	ID        string `json:"id"`
	BAG_ID    string `json:"bag_id"`
	Street    string `json:"street"`
	Number    string `json:"number"`
	Postcode  string `json:"postcode"`
	City      string `json:"city"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// AddressSearchResult contains address search results
type AddressSearchResult struct {
	Addresses []Address `json:"addresses"`
	Total     int       `json:"total"`
}
