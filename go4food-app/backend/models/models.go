package models

type FoodItemRequest struct {
	Item string `json:"item" binding:"required"`
}

type FoodResponse struct {
	Message string `json:"message"`
	Item    string `json:"item"`
}
