package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Morphhed/mbgsehat/internal/delivery/http/request"
	"github.com/Morphhed/mbgsehat/internal/delivery/http/response"
	"github.com/Morphhed/mbgsehat/internal/domain"
	"github.com/Morphhed/mbgsehat/internal/repository"
)

type SensorHandler struct {
	Repo *repository.SensorRepository
}

func NewSensorHandler(repo *repository.SensorRepository) *SensorHandler {
	return &SensorHandler{Repo: repo}
}

func (h *SensorHandler) ReceiveData(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(response.BaseResponse{Message: "Method not allowed"})
		return
	}

	defer r.Body.Close()

	var req request.SensorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response.BaseResponse{Message: "Bad request format"})
		return
	}

	sensorData := domain.SensorData{
		Temperature: req.Temperature,
		Humidity:    req.Humidity,
		GasValue:    req.GasValue,
		PHValue:     req.PHValue,
		Status:      req.Status,
	}

	if err := h.Repo.Insert(sensorData); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response.BaseResponse{Message: "Failed to save data"})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response.BaseResponse{Message: "Data saved successfully"})
}

func (h *SensorHandler) GetLatestData(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(response.BaseResponse{Message: "Method not allowed"})
		return
	}

	data, err := h.Repo.GetLatest()
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(response.BaseResponse{Message: "Data not found"})
		return
	}

	res := response.SensorResponse{
		Temperature: data.Temperature,
		Humidity:    data.Humidity,
		GasValue:    data.GasValue,
		PHValue:     data.PHValue,
		Status:      data.Status,
		Timestamp:   data.CreatedAt.Format("2006-01-02 15:04:05"),
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}
