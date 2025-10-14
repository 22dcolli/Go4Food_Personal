package main

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// --- models ---

type StringSlice []string

// Value implements driver.Valuer
func (s StringSlice) Value() (driver.Value, error) {
	if s == nil {
		return "[]", nil
	}
	b, err := json.Marshal(s)
	return string(b), err
}

// Scan implements sql.Scanner
func (s *StringSlice) Scan(src interface{}) error {
	if src == nil {
		*s = []string{}
		return nil
	}
	switch v := src.(type) {
	case string:
		return json.Unmarshal([]byte(v), s)
	case []byte:
		return json.Unmarshal(v, s)
	default:
		return fmt.Errorf("unsupported type: %T", src)
	}
}

type Restaurant struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	Name      string     `json:"name"`
	Address   string     `json:"address"`
	MenuItems []MenuItem `json:"menu_items" gorm:"constraint:OnDelete:CASCADE"`
	Reviews   []Review   `json:"reviews" gorm:"constraint:OnDelete:CASCADE"`
	Photos    []Photo    `json:"photos" gorm:"constraint:OnDelete:CASCADE"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type MenuItem struct {
	ID           uint        `gorm:"primaryKey" json:"id"`
	RestaurantID uint        `json:"restaurant_id"`
	Name         string      `json:"name"`
	Description  string      `json:"description"`
	PriceCents   int         `json:"price_cents"`
	Allergens    StringSlice `json:"allergens" gorm:"type:TEXT"` // stored as JSON string
}

type Review struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	RestaurantID uint      `json:"restaurant_id"`
	Author       string    `json:"author"`
	Rating       int       `json:"rating"` // 1..5
	Comment      string    `json:"comment"`
	CreatedAt    time.Time `json:"created_at"`
}

type Photo struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	RestaurantID uint      `json:"restaurant_id"`
	Filename     string    `json:"filename"`
	Caption      string    `json:"caption"`
	CreatedAt    time.Time `json:"created_at"`
}

// --- DTOs ---
type createReviewDTO struct {
	Author  string `json:"author" binding:"required"`
	Rating  int    `json:"rating" binding:"required,min=1,max=5"`
	Comment string `json:"comment"`
}

func main() {
	// ensure upload dir exists
	uploadDir := "./uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatalf("cannot create upload dir: %v", err)
	}

	// init DB
	db, err := gorm.Open(sqlite.Open("foodfinder.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}

	if err := db.AutoMigrate(&Restaurant{}, &MenuItem{}, &Review{}, &Photo{}); err != nil {
		log.Fatalf("migrate failed: %v", err)
	}

	// seed sample data if none
	var count int64
	db.Model(&Restaurant{}).Count(&count)
	if count == 0 {
		seed(db)
	}

	r := gin.Default()

	// CORS config
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		AllowCredentials: true,
	}))

	api := r.Group("/api")
	{
		api.GET("/restaurants", func(c *gin.Context) {
			var restaurants []Restaurant
			if err := db.Preload("MenuItems").Preload("Reviews").Preload("Photos").Find(&restaurants).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, restaurants)
		})

		api.GET("/restaurants/:id", func(c *gin.Context) {
			id := c.Param("id")
			var rstr Restaurant
			if err := db.Preload("MenuItems").Preload("Reviews").Preload("Photos").First(&rstr, id).Error; err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
				return
			}
			c.JSON(http.StatusOK, rstr)
		})

		api.POST("/restaurants", func(c *gin.Context) {
			var rstr Restaurant
			if err := c.ShouldBindJSON(&rstr); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			if err := db.Create(&rstr).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, rstr)
		})

		api.POST("/restaurants/:id/reviews", func(c *gin.Context) {
			id := c.Param("id")
			var dto createReviewDTO
			if err := c.ShouldBindJSON(&dto); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			// check restaurant exists
			var rstr Restaurant
			if err := db.First(&rstr, id).Error; err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "restaurant not found"})
				return
			}
			rev := Review{
				RestaurantID: rstr.ID,
				Author:       dto.Author,
				Rating:       dto.Rating,
				Comment:      dto.Comment,
				CreatedAt:    time.Now(),
			}
			if err := db.Create(&rev).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, rev)
		})

		// upload photo
		api.POST("/restaurants/:id/photos", func(c *gin.Context) {
			id := c.Param("id")
			restaurantID, err := strconv.ParseUint(id, 10, 64)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
				return
			}
			// check restaurant exists
			var rstr Restaurant
			if err := db.First(&rstr, restaurantID).Error; err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "restaurant not found"})
				return
			}

			file, header, err := c.Request.FormFile("photo")
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "photo is required"})
				return
			}
			defer file.Close()

			// optional caption
			caption := c.Request.FormValue("caption")

			// sanitize filename and create unique name
			ext := filepath.Ext(header.Filename)
			filename := fmt.Sprintf("%d_%d%s", restaurantID, time.Now().UnixNano(), ext)
			dst := filepath.Join(uploadDir, filename)
			out, err := os.Create(dst)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot save file"})
				return
			}
			defer out.Close()
			if _, err := io.Copy(out, file); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot write file"})
				return
			}

			photo := Photo{
				RestaurantID: uint(restaurantID),
				Filename:     filename,
				Caption:      caption,
				CreatedAt:    time.Now(),
			}
			if err := db.Create(&photo).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, photo)
		})
	}

	// serve uploaded photos statically
	r.Static("/uploads", uploadDir)

	// small health route
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	addr := ":8080"
	log.Printf("listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server quit: %v", err)
	}
}

// seed sample data
func seed(db *gorm.DB) {
	r1 := Restaurant{
		Name:    "Sunny Side Cafe",
		Address: "123 Maple St",
		MenuItems: []MenuItem{
			{Name: "Avocado Toast", Description: "Sourdough, smashed avocado, chili", PriceCents: 1299, Allergens: StringSlice{"gluten"}},
			{Name: "Greek Yogurt Bowl", Description: "Honey, granola, berries", PriceCents: 899, Allergens: StringSlice{"nuts", "dairy"}},
		},
		Reviews: []Review{
			{Author: "Alice", Rating: 5, Comment: "Love it!", CreatedAt: time.Now().Add(-48 * time.Hour)},
			{Author: "Bob", Rating: 4, Comment: "Great coffee.", CreatedAt: time.Now().Add(-24 * time.Hour)},
		},
	}
	r2 := Restaurant{
		Name:    "Pasta Perch",
		Address: "456 Oak Ave",
		MenuItems: []MenuItem{
			{Name: "Spaghetti Bolognese", Description: "Slow-cooked beef ragù", PriceCents: 1499, Allergens: StringSlice{"gluten"}},
			{Name: "Pesto Linguine", Description: "Basil pesto, pine nuts", PriceCents: 1399, Allergens: StringSlice{"nuts"}},
		},
		Reviews: []Review{
			{Author: "Carlos", Rating: 5, Comment: "Authentic!", CreatedAt: time.Now().Add(-72 * time.Hour)},
		},
	}
	if err := db.Create(&r1).Error; err != nil {
		log.Printf("seed error: %v", err)
	}
	if err := db.Create(&r2).Error; err != nil {
		log.Printf("seed error: %v", err)
	}
}