package domain

import "time"

type SensorData struct {
	ID          int       `json:"id"`
	Temperature float64   `json:"temperature"`
	Humidity    float64   `json:"humidity"`
	GasValue    int       `json:"gas_value"`
	PHValue     float64   `json:"ph_value"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}
