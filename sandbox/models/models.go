package models

// Request and response models for the API

type RestaurantRequestParameters struct {
	SearchString string
	Distance     float64
	Price        float64
}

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

// Database models

type User struct {
	ID           int     `json:"id"`
	Email        string  `json:"email"`
	PasswordHash string  `json:"-"`
	FirstName    string  `json:"first_name"`
	LastName     string  `json:"last_name"`
	LastKnownLat float64 `json:"last_known_lat"`
	LastKnownLon float64 `json:"last_known_lon"`
	CreatedAt    string  `json:"created_at"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UserAllergy struct {
	ID           int    `json:"id"`
	UserID       int    `json:"user_id"`
	AllergenName string `json:"allergen_name"`
}

type CreateUserRequest struct {
	Email        string  `json:"email" binding:"required"`
	PasswordHash string  `json:"password"`
	FirstName    string  `json:"first_name"`
	LastName     string  `json:"last_name"`
	LastKnownLat float64 `json:"last_known_lat"`
	LastKnownLon float64 `json:"last_known_lon"`
}

type Restaurant struct {
	ID            int     `json:"id"`
	PlaceID       string  `json:"place_id"`
	Name          string  `json:"name"`
	Address       string  `json:"address"`
	Latitude      float64 `json:"latitude"`
	Longitude     float64 `json:"longitude"`
	WebsiteURL    string  `json:"website_url"`
	LastScrapedAt string  `json:"last_scraped_at"`
}

type MenuItem struct {
	ID           int    `json:"id"`
	RestaurantID int    `json:"restaurant_id"`
	ItemName     string `json:"item_name"`
	Price        string `json:"price"`
	Description  string `json:"description"`
}

type ItemAllergen struct {
	ID           int    `json:"id"`
	ItemID       int    `json:"item_id"`
	AllergenName string `json:"allergen_name"`
}

type ItemDietaryTag struct {
	ID      int    `json:"id"`
	ItemID  int    `json:"item_id"`
	TagName string `json:"tag_name"`
}

// Search models for map/results page

type SearchResult struct {
	RestaurantID  int      `json:"restaurant_id"`
	PlaceID       string   `json:"place_id"`
	Name          string   `json:"name"`
	Address       string   `json:"address"`
	Latitude      float64  `json:"latitude"`
	Longitude     float64  `json:"longitude"`
	WebsiteURL    string   `json:"website_url"`
	MenuItemID    int      `json:"menu_item_id"`
	MatchedItem   string   `json:"matched_item"`
	Price         string   `json:"price"`
	Description   string   `json:"description"`
	Allergens     []string `json:"allergens"`
	DietaryTags   []string `json:"dietary_tags"`
	DistanceMiles *float64 `json:"distance_miles,omitempty"`
	MatchScore    int      `json:"match_score"`
	ResultScore   float64  `json:"result_score"`
}

type SearchResponse struct {
	Item    string         `json:"item"`
	Count   int            `json:"count"`
	Results []SearchResult `json:"results"`
}
