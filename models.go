package main

import (
	// "github.com/JiayingJJ/BackendDigiTwin4AgroDiv/internal/database"
)

type Crop struct {
	N           int64   `json:"n"`
	P           int64   `json:"p"`
	K           int64   `json:"k"`
	Temperature float64 `json:"temperature"`
	Humidity    float64 `json:"humidity"`
	Ph          float64 `json:"ph"`
	Rainfall    float64 `json:"rainfall"`
	Label       string  `json:"label"`
}

// func databaseUserToUser(crop database.Crop) Crop {
// 	return Crop{
// 		N:           crop.N,
// 		P:           crop.P,
// 		K:           crop.K,
// 		Temperature: crop.Temperature,
// 		Humidity:    crop.Humidity,
// 		Ph:          crop.Ph,
// 		Rainfall:    crop.Rainfall,
// 		Label:       crop.Label,
// 	}
// }
