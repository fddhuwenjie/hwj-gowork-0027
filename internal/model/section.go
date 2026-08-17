package model

// Section 线路区段
type Section struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	StartMileage float64 `json:"start_mileage"` // 起始里程（km）
	EndMileage   float64 `json:"end_mileage"`   // 结束里程（km）
}
