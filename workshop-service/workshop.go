package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
)

type Workshop struct {
	Name         string   `json:"name"`
	Date         string   `json:"date"`
	Presentator  string   `json:"presentator"`
	Participants []string `json:"participants"`
	SweaterScore int8     `json:"sweaterscore"`
}

var defaultSweaterScore, _ = strconv.ParseInt(os.Getenv("DEFAULT_SWEATERSCORE"), 10, 8)

var workshop = Workshop{
	Name:         "ALM Workshop",
	Date:         "17/12/2026",
	Presentator:  "AE Consultants",
	Participants: []string{"John Doe", "Mary Little Lamb", "Chuck Norris", "Wout Slaets"},
	SweaterScore: int8(defaultSweaterScore),
}

func getWorkshopHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, workshop)
}

func isValidSweaterScore(score int8) bool {
	return score >= 1 && score <= 10
}

func postWorkshopHandler(w http.ResponseWriter, r *http.Request) {
	// Decode the incoming JSON data into a new Workshop struct
	var newWorkshop Workshop
	err := json.NewDecoder(r.Body).Decode(&newWorkshop)
	if err != nil {
		http.Error(w, "Invalid JSON data", http.StatusBadRequest)
		return
	}

	if !isValidSweaterScore(newWorkshop.SweaterScore) {
		http.Error(w, "SweaterScore must be between 1 and 10", http.StatusBadRequest)
		return
	}

	// Update the workshop details
	workshop = newWorkshop

	writeJSON(w, http.StatusOK, workshop)
}

func WorkshopHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		getWorkshopHandler(w, r)
	case "POST":
		postWorkshopHandler(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
