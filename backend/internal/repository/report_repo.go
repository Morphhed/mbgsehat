package repository

import (
	"database/sql"

	"github.com/Morphhed/mbgsehat/internal/domain"
)

type ReportRepository struct {
	DB *sql.DB
}

func NewReportRepository(db *sql.DB) *ReportRepository {
	return &ReportRepository{DB: db}
}

func (r *ReportRepository) InsertReport(data domain.Report) error {
	query := `INSERT INTO reports 
		(city_name, district_name, food_type, food_qty, gas_value, temperature, ph_value, status, time_range, photo_mbg, photo_school) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	_, err := r.DB.Exec(query, data.CityName, data.DistrictName, data.FoodType, data.FoodQty, data.GasValue, data.Temperature, data.PHValue, data.Status, data.TimeRange, data.PhotoMBG, data.PhotoSchool)
	return err
}

func (r *ReportRepository) GetAllReports() ([]domain.Report, error) {
	rows, err := r.DB.Query(`SELECT id, city_name, district_name, food_type, food_qty, gas_value, temperature, ph_value, status, time_range, photo_mbg, photo_school, created_at FROM reports ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []domain.Report
	for rows.Next() {
		var d domain.Report
		if err := rows.Scan(&d.ID, &d.CityName, &d.DistrictName, &d.FoodType, &d.FoodQty, &d.GasValue, &d.Temperature, &d.PHValue, &d.Status, &d.TimeRange, &d.CreatedAt); err != nil {
			return nil, err
		}
		reports = append(reports, d)
	}
	return reports, nil
}
