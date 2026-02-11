package models

type FoodItemRequest struct {
	Item string `json:"item" binding:"required"`
}

type FoodResponse struct {
	Message string `json:"message"`
	Item    string `json:"item"`
}

type FilterRequest struct {
	Distance float64 `json:"distance" binding:"required"`
	Price    float64 `json:"price" binding:"required"`
}

type FilterResponse struct {
	Message  string  `json:"message"`
	Distance float64 `json:"distance,omitempty"`
	Price    float64 `json:"price,omitempty"`
}
