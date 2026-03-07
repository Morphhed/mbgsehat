package request

type ReportRequest struct {
	CityName     string
	DistrictName string
	FoodType     string
	FoodQty      int
	GasValue     int
	Temperature  float64
	PHValue      float64
	Status       string
	TimeRange    string
}
