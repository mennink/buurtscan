package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/mennink/buurtscan/internal/services"
)

type Handlers struct {
	db           *sql.DB
	pdokService  *services.PDOKService
	cbsService   *services.CBSService
	rvoService   *services.RVOService
}

func New(db *sql.DB) *Handlers {
	return &Handlers{
		db:           db,
		pdokService:  services.NewPDOKService(""),
		cbsService:   services.NewCBSService(""),
		rvoService:   services.NewRVOService(""),
	}
}

// HandleHome serves the homepage
func (h *Handlers) HandleHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`<!DOCTYPE html>
<html>
<head>
	<title>BuurtScan</title>
	<script src="https://unpkg.com/htmx.org"></script>
	<link href="https://cdn.jsdelivr.net/npm/daisyui@3/dist/full.css" rel="stylesheet" type="text/css" />
	<script src="https://cdn.tailwindcss.com"></script>
</head>
<body class="bg-base-200">
	<div class="navbar bg-primary text-primary-content">
		<h1 class="text-2xl font-bold">🏡 BuurtScan</h1>
	</div>
	<div class="container mx-auto p-4">
		<div class="card bg-base-100 shadow-xl">
			<div class="card-body">
				<h2 class="card-title">Find Your Neighborhood</h2>
				<input 
					type="text" 
					placeholder="Enter address or postcode..."
					class="input input-bordered w-full"
					hx-get="/api/addresses"
					hx-trigger="keyup changed delay:500ms"
					hx-target="#results"
				>
				<div id="results"></div>
			</div>
		</div>
	</div>
</body>
</html>`))
}

// HandleAddressSearch handles address autocomplete requests
func (h *Handlers) HandleAddressSearch(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "query parameter required"})
		return
	}

	result, err := h.pdokService.SearchAddresses(query)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// HandleNeighborhood returns neighborhood statistics
func (h *Handlers) HandleNeighborhood(w http.ResponseWriter, r *http.Request) {
	postcode := r.PathValue("postcode")
	
	// Placeholder response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"postcode": postcode,
		"status":   "neighborhood data not yet implemented",
	})
}

// HandleEnergyLabel returns energy label information
func (h *Handlers) HandleEnergyLabel(w http.ResponseWriter, r *http.Request) {
	bagid := r.PathValue("bagid")
	
	// Placeholder response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"bagid":  bagid,
		"status": "energy label data not yet implemented",
	})
}
