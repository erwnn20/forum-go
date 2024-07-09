package utils

import (
	"encoding/json"
	"net/http"
)

type Notification struct {
	Status      string `json:"status"`
	Message     string `json:"message"`
	Color       string `json:"color"`
	Title       string `json:"title"`
	DisplayTime int    `json:"displayTime"`
}

func SendNotification(w http.ResponseWriter, notification Notification) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	err := json.NewEncoder(w).Encode(notification)
	if err != nil {
		return
	}
}
