package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

type TemperatureResponse struct {
	Value       float64   `json:"value"`
	Unit        string    `json:"unit"`
	Timestamp   time.Time `json:"timestamp"`
	Location    string    `json:"location"`
	Status      string    `json:"status"`
	SensorID    string    `json:"sensor_id"`
	SensorType  string    `json:"sensor_type"`
	Description string    `json:"description"`
}

func main() {
	src := rand.NewSource(time.Now().UnixNano())
	rnd := rand.New(src)

	router := mux.NewRouter()

	router.HandleFunc("/temperature/{sensorID}", func(w http.ResponseWriter, r *http.Request) {
		sensorHandler(w, r, rnd)
	}).Methods("GET")

	router.HandleFunc("/temperature", func(w http.ResponseWriter, r *http.Request) {
		temperatureByLocationHandler(w, r, rnd)
	}).Methods("GET")

	fmt.Println("Temperature API is running on :8081")
	http.ListenAndServe(":8081", router)
}

func sensorHandler(w http.ResponseWriter, r *http.Request, rnd *rand.Rand) {
	w.Header().Set("Content-Type", "application/json")

	vars := mux.Vars(r)
	sensorID := vars["sensorID"]

	location := getLocationBySensorID(sensorID)
	if sensorID == "" {
		sensorID = getSensorIDByLocation(location)
	}
	temperature := generateRandomTemperature(rnd)
	timestamp := time.Now()

	response := TemperatureResponse{
		Value:       temperature,
		Unit:        "°C",
		Timestamp:   timestamp,
		Location:    location,
		Status:      "active",
		SensorID:    sensorID,
		SensorType:  "temperature",
		Description: fmt.Sprintf("Temperature sensor in %s", location),
	}

	json.NewEncoder(w).Encode(response)
}

func temperatureByLocationHandler(w http.ResponseWriter, r *http.Request, rnd *rand.Rand) {
	w.Header().Set("Content-Type", "application/json")

	location := r.URL.Query().Get("location")

	sensorID := getSensorIDByLocation(location)
	temperature := generateRandomTemperature(rnd)
	timestamp := time.Now()

	response := TemperatureResponse{
		Value:       temperature,
		Unit:        "°C",
		Timestamp:   timestamp,
		Location:    location,
		Status:      "active",
		SensorID:    sensorID,
		SensorType:  "temperature",
		Description: fmt.Sprintf("Temperature sensor in %s", location),
	}

	json.NewEncoder(w).Encode(response)
}

func getLocationBySensorID(sensorID string) string {
	switch sensorID {
	case "1":
		return "Living Room"
	case "2":
		return "Bedroom"
	case "3":
		return "Kitchen"
	default:
		return "Unknown"
	}
}

func getSensorIDByLocation(location string) string {
	switch location {
	case "Living Room":
		return "1"
	case "Bedroom":
		return "2"
	case "Kitchen":
		return "3"
	default:
		return "0"
	}
}

func generateRandomTemperature(rnd *rand.Rand) float64 {
	min, max := -20.0, 40.0
	temp := min + rnd.Float64()*(max-min)
	return roundToOneDecimal(temp)
}

func roundToOneDecimal(num float64) float64 {
	return math.Round(num*10) / 10
}
