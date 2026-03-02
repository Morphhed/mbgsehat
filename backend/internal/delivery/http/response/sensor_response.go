package response

type SensorResponse struct {
	Temperature float64 `json:"temperature"`
	Humidity    float64 `json:"humidity"`
	GasValue    int     `json:"gas_value"`
	PHValue     float64 `json:"ph_value"`
	Status      string  `json:"status"`
	Timestamp   string  `json:"timestamp"`
}

type BaseResponse struct {
	Message string `json:"message"`
}
