package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"testrabbit/database"
	"testrabbit/models"
)

// GetCountries handles the GET /countries endpoint
func GetCountries(w http.ResponseWriter, r *http.Request) {
	// Set response headers
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// Execute the query
	countries, err := fetchCountries()
	if err != nil {
		log.Printf("Error fetching countries: %v", err)
		http.Error(w, `{"error": "Internal server error"}`, http.StatusInternalServerError)
		return
	}

	// Encode and send response
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    countries,
		"count":   len(countries),
	}); err != nil {
		log.Printf("Error encoding response: %v", err)
		http.Error(w, `{"error": "Internal server error"}`, http.StatusInternalServerError)
	}
}

// fetchCountries executes the SQL query and returns the results
func fetchCountries() ([]models.Country, error) {
	query := `
		SELECT 
			id,
			code,
			created_at,
			description,
			image_url,
			name,
			ordinal,
			phone_code,
			status,
			updated_at
		FROM country 
		WHERE status = 1 
		ORDER BY ordinal 
		FETCH FIRST 20 ROWS ONLY`

	rows, err := database.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var countries []models.Country

	for rows.Next() {
		var country models.Country

		err := rows.Scan(
			&country.ID,
			&country.Code,
			&country.CreatedAt,
			&country.Description,
			&country.ImageURL,
			&country.Name,
			&country.Ordinal,
			&country.PhoneCode,
			&country.Status,
			&country.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		countries = append(countries, country)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return countries, nil
}
