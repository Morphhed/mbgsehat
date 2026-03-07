package repository

import (
	"database/sql"

	"github.com/Morphhed/mbgsehat/internal/domain"
)

type SensorRepository struct {
	DB *sql.DB
}

func NewSensorRepository(db *sql.DB) *SensorRepository {
	return &SensorRepository{DB: db}
}

func (r *SensorRepository) Insert(data domain.SensorData) error {
	query := `INSERT INTO sensor_data (temperature, humidity, gas_value, ph_value, status) VALUES ($1, $2, $3, $4, $5)`
	_, err := r.DB.Exec(query, data.Temperature, data.Humidity, data.GasValue, data.PHValue, data.Status)
	return err
}

func (r *SensorRepository) GetLatest() (domain.SensorData, error) {
	var data domain.SensorData
	query := `SELECT id, temperature, humidity, gas_value, ph_value, status, created_at FROM sensor_data ORDER BY created_at DESC LIMIT 1`
	err := r.DB.QueryRow(query).Scan(
		&data.ID, &data.Temperature, &data.Humidity,
		&data.GasValue, &data.PHValue, &data.Status, &data.CreatedAt,
	)
	return data, err
}
