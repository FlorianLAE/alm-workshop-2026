package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
)

const fallbackSweaterScore = 5

type Workshop struct {
	Name         string   `json:"name"`
	Date         string   `json:"date"`
	Presentator  string   `json:"presentator"`
	Participants []string `json:"participants"`
	SweaterScore int      `json:"sweaterScore"`
}

var workshop = Workshop{
	Name:         "ALM Workshop",
	Date:         "17/12/2026",
	Presentator:  "AE Consultants",
	Participants: []string{"John Doe", "Mary Little Lamb", "Chuck Norris", "Florian Lebrun"},
	SweaterScore: defaultSweaterScore(),
}

// validateSweaterScore checks that the score is within 1-10.
func validateSweaterScore(score int) error {
	if score < 1 || score > 10 {
		return fmt.Errorf("sweaterScore must be between 1 and 10, got %d", score)
	}
	return nil
}

// defaultSweaterScore reads SWEATER_SCORE from the environment,
// falling back to fallbackSweaterScore if it's missing or invalid.
func defaultSweaterScore() int {
	raw := os.Getenv("SWEATER_SCORE")
	if raw == "" {
		return fallbackSweaterScore
	}
	score, err := strconv.Atoi(raw)
	if err != nil {
		log.Printf("SWEATER_SCORE %q is not a number, using %d", raw, fallbackSweaterScore)
		return fallbackSweaterScore
	}
	if err := validateSweaterScore(score); err != nil {
		log.Printf("SWEATER_SCORE: %v, using %d", err, fallbackSweaterScore)
		return fallbackSweaterScore
	}
	return score
}

func getWorkshopHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(workshop)
}

func postWorkshopHandler(w http.ResponseWriter, r *http.Request) {
	var newWorkshop Workshop
	if err := json.NewDecoder(r.Body).Decode(&newWorkshop); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid JSON data"))
		return
	}

	// No sweaterScore in the request: use the default from the environment
	if newWorkshop.SweaterScore == 0 {
		newWorkshop.SweaterScore = defaultSweaterScore()
	}

	if err := validateSweaterScore(newWorkshop.SweaterScore); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(err.Error()))
		return
	}

	workshop = newWorkshop

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(workshop)
}

func WorkshopHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		getWorkshopHandler(w, r)
	case "POST":
		postWorkshopHandler(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Write([]byte("Method not allowed"))
	}
}
