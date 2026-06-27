package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type PDOKService struct {
	apiKey string
	client *http.Client
}

func NewPDOKService(apiKey string) *PDOKService {
	return &PDOKService{
		apiKey: apiKey,
		client: &http.Client{},
	}
}

// SearchAddresses searches for addresses using PDOK BAG API
func (s *PDOKService) SearchAddresses(query string) (interface{}, error) {
	baseURL := "https://api.pdok.nl/bzk/locatieserver/search/free"
	
	params := url.Values{}
	params.Add("q", query)
	params.Add("rows", "10")
	
	url := fmt.Sprintf("%s?%s", baseURL, params.Encode())
	
	resp, err := s.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to search addresses: %w", err)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	
	var result interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	
	return result, nil
}
