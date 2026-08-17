package model

// Reading 里程点读数
type Reading struct {
	TaskID   string  `json:"task_id"`
	Mileage  float64 `json:"mileage"`  // 里程（km）
	Vertical float64 `json:"vertical"` // 高低不平顺值（mm）
	Lateral  float64 `json:"lateral"`  // 轨向不平顺值（mm）
}
