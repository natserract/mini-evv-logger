package dtos

import "time"

type EndVisitRequestDTO struct {
	OccurrenceID string `json:"occurrence_id" binding:"required"`

	// Timestamp
	CheckOutTime time.Time `json:"check_out_time" binding:"required"`

	// Location
	Latitude   float64 `json:"latitude" binding:"required"`
	Longitude  float64 `json:"longitude" binding:"required"`
	Address    string  `json:"address" binding:"required"`
	City       string  `json:"city"`
	Region     string  `json:"region"`
	State      string  `json:"state"`
	Country    string  `json:"country"`
	PostCode   string  `json:"post_code"`
	TimeZone   string  `json:"time_zone"`
	GMapIFrame string  `json:"gmap_iframe"`
}
