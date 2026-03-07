package response

type ReportResponse struct {
	ID           int     `json:"id"`
	CityName     string  `json:"city_name"`
	DistrictName string  `json:"district_name"`
	FoodType     string  `json:"food_type"`
	FoodQty      int     `json:"food_qty"`
	GasValue     int     `json:"gas_value"`
	Temperature  float64 `json:"temperature"`
	PHValue      float64 `json:"ph_value"`
	Status       string  `json:"status"`
	TimeRange    string  `json:"time_range"`
	PhotoMBG     string  `json:"photo_mbg"`
	PhotoSchool  string  `json:"photo_school"`
	CreatedAt    string  `json:"created_at"`
}
