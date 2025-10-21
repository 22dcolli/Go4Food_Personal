package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	_ "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

type Server struct {
	db        *sql.DB
	jwtSecret []byte
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	dsn := getEnv("DB_DSN", "go4:go4pass@tcp(localhost:3306)/go4food?parseTime=true")
	secret := []byte(getEnv("JWT_SECRET", "devsecret"))
	port := getEnv("API_PORT", "8080")
	origin := getEnv("CORS_ORIGIN", "http://localhost:5173")

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	s := &Server{db: db, jwtSecret: secret}

	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{origin},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	r.Post("/auth/register", s.handleRegister)
	r.Post("/auth/login", s.handleLogin)

	r.Route("/user", func(r chi.Router) {
		r.Get("/profile", s.authRequired(s.handleGetProfile))
		r.Put("/allergens", s.authRequired(s.handlePutAllergens))
	})

	r.Get("/search", s.handleSearch)
	r.Get("/places/{id}", s.handlePlace)

	log.Printf("API listening on :%s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal(err)
	}
}

// --- Auth (JWT in HTTP-only cookie) ---

type user struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	if !strings.Contains(in.Email, "@") || len(in.Password) < 6 {
		http.Error(w, "invalid input", 400)
		return
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	res, err := s.db.Exec(`INSERT INTO users (email, password_hash) VALUES (?,?)`, in.Email, string(hash))
	if err != nil {
		http.Error(w, "email exists?", 400)
		return
	}
	uid, _ := res.LastInsertId()
	setAuthCookie(w, uid, s.jwtSecret)
	json.NewEncoder(w).Encode(user{ID: uid, Email: in.Email})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	var id int64
	var hash string
	err := s.db.QueryRow(`SELECT id, password_hash FROM users WHERE email=?`, in.Email).Scan(&id, &hash)
	if err != nil {
		http.Error(w, "invalid creds", 401)
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
		http.Error(w, "invalid creds", 401)
		return
	}
	setAuthCookie(w, id, s.jwtSecret)
	json.NewEncoder(w).Encode(user{ID: id, Email: in.Email})
}

// simple HMAC-less cookie (dev only). Replace with proper JWT lib for prod.
func setAuthCookie(w http.ResponseWriter, userID int64, secret []byte) {
	// naive token: userID|timestamp
	token := strconv.FormatInt(userID, 10) + "|" + strconv.FormatInt(time.Now().Unix(), 10)
	http.SetCookie(w, &http.Cookie{
		Name:     "go4_auth",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(24 * time.Hour),
	})
}

func (s *Server) authRequired(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("go4_auth")
		if err != nil || c.Value == "" {
			http.Error(w, "unauthorized", 401)
			return
		}
		// parse user id (naive)
		parts := strings.SplitN(c.Value, "|", 2)
		if len(parts) != 2 {
			http.Error(w, "unauthorized", 401)
			return
		}
		uid, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil {
			http.Error(w, "unauthorized", 401)
			return
		}
		// attach uid to context via header (simple)
		r.Header.Set("X-User-ID", strconv.FormatInt(uid, 10))
		next(w, r)
	}
}

func (s *Server) handleGetProfile(w http.ResponseWriter, r *http.Request) {
	uid, _ := strconv.ParseInt(r.Header.Get("X-User-ID"), 10, 64)
	var email string
	err := s.db.QueryRow(`SELECT email FROM users WHERE id=?`, uid).Scan(&email)
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}
	// fetch allergens
	rows, _ := s.db.Query(`SELECT a.name FROM user_allergens ua JOIN allergens a ON a.id=ua.allergen_id WHERE ua.user_id=?`, uid)
	defer rows.Close()
	var alls []string
	for rows.Next() {
		var n string
		rows.Scan(&n)
		alls = append(alls, n)
	}
	json.NewEncoder(w).Encode(struct {
		ID        int64    `json:"id"`
		Email     string   `json:"email"`
		Allergens []string `json:"allergens"`
	}{uid, email, alls})
}

func (s *Server) handlePutAllergens(w http.ResponseWriter, r *http.Request) {
	uid, _ := strconv.ParseInt(r.Header.Get("X-User-ID"), 10, 64)
	var in struct {
		Allergens []string `json:"allergens"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	tx, _ := s.db.Begin()
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM user_allergens WHERE user_id=?`, uid); err != nil {
		http.Error(w, "db", 500)
		return
	}
	for _, name := range in.Allergens {
		var aid int64
		err := tx.QueryRow(`SELECT id FROM allergens WHERE name=?`, name).Scan(&aid)
		if err != nil {
			res, err2 := tx.Exec(`INSERT INTO allergens (name) VALUES (?)`, name)
			if err2 != nil {
				http.Error(w, "db", 500)
				return
			}
			aid, _ = res.LastInsertId()
		}
		if _, err := tx.Exec(`INSERT INTO user_allergens (user_id, allergen_id) VALUES (?,?)`, uid, aid); err != nil {
			http.Error(w, "db", 500)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		http.Error(w, "db", 500)
		return
	}
	w.WriteHeader(204)
}

// --- Search & Ranking ---

type Place struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Lat         float64  `json:"lat"`
	Lng         float64  `json:"lng"`
	Categories  []string `json:"categories"`
	PriceLevel  *int     `json:"priceLevel,omitempty"`
	MenuItems   []string `json:"menuItems,omitempty"`
	Allergens   []string `json:"allergens,omitempty"`
	RatingAvg   float64  `json:"ratingAvg"`
	RatingCount int      `json:"ratingCount"`
	DistanceKm  float64  `json:"distanceKm"`
	Score       float64  `json:"score"`
	AllergySafe bool     `json:"allergySafe"`
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, _ := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	cats := strings.Split(strings.TrimSpace(r.URL.Query().Get("categories")), ",")
	priceMaxStr := r.URL.Query().Get("priceMax")
	distMaxStr := r.URL.Query().Get("distanceKmMax")
	var priceMax *int
	if priceMaxStr != "" {
		if pm, err := strconv.Atoi(priceMaxStr); err == nil {
			priceMax = &pm
		}
	}
	var distMaxKm *float64
	if distMaxStr != "" {
		if d, err := strconv.ParseFloat(distMaxStr, 64); err == nil {
			distMaxKm = &d
		}
	}

	// user allergens (optional)
	var userAllergens []string
	if c, err := r.Cookie("go4_auth"); err == nil && c.Value != "" {
		parts := strings.SplitN(c.Value, "|", 2)
		if len(parts) == 2 {
			if uid, err := strconv.ParseInt(parts[0], 10, 64); err == nil {
				rows, _ := s.db.Query(`SELECT a.name FROM user_allergens ua JOIN allergens a ON a.id=ua.allergen_id WHERE ua.user_id=?`, uid)
				defer rows.Close()
				for rows.Next() {
					var n string
					rows.Scan(&n)
					userAllergens = append(userAllergens, n)
				}
			}
		}
	}

	// pull places
	rows, err := s.db.Query(`SELECT id, name, lat, lng, categories, price_level, menu, allergens, rating_avg, rating_count FROM places`)
	if err != nil {
		http.Error(w, "db", 500)
		return
	}
	defer rows.Close()

	var out []Place
	for rows.Next() {
		var p Place
		var catsJSON, menuJSON, alJSON sql.NullString
		var price sql.NullInt64
		rows.Scan(&p.ID, &p.Name, &p.Lat, &p.Lng, &catsJSON, &price, &menuJSON, &alJSON, &p.RatingAvg, &p.RatingCount)
		// parse json columns
		p.Categories = parseJSONArray(catsJSON.String)
		p.MenuItems = parseJSONItems(menuJSON.String)
		p.Allergens = parseVenueAllergens(alJSON.String)
		if price.Valid {
			v := int(price.Int64)
			p.PriceLevel = &v
		}

		// filters
		if priceMax != nil && p.PriceLevel != nil && *p.PriceLevel > *priceMax {
			continue
		}
		if len(cats) > 0 && cats[0] != "" && !anyInLower(p.Categories, cats) {
			continue
		}
		if q != "" && !containsAnyLower([]string{p.Name}, []string{q}) && !anyInLower(p.MenuItems, []string{q}) {
			continue
		}

		p.DistanceKm = haversine(lat, lng, p.Lat, p.Lng)
		if distMaxKm != nil && p.DistanceKm > *distMaxKm {
			continue
		}

		// allergy safety
		allergySafe := isAllergySafe(userAllergens, p.Allergens)
		p.AllergySafe = allergySafe

		// scoring
		p.Score = scorePlace(p, q, cats, userAllergens)
		out = append(out, p)
	}
	// sort by score desc
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].Score > out[i].Score {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	json.NewEncoder(w).Encode(out)
}

func (s *Server) handlePlace(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, _ := strconv.ParseInt(idStr, 10, 64)
	var p Place
	var catsJSON, menuJSON, alJSON sql.NullString
	var price sql.NullInt64
	err := s.db.QueryRow(`SELECT id, name, lat, lng, categories, price_level, menu, allergens, rating_avg, rating_count FROM places WHERE id=?`, id).
		Scan(&p.ID, &p.Name, &p.Lat, &p.Lng, &catsJSON, &price, &menuJSON, &alJSON, &p.RatingAvg, &p.RatingCount)
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}
	p.Categories = parseJSONArray(catsJSON.String)
	p.MenuItems = parseJSONItems(menuJSON.String)
	p.Allergens = parseVenueAllergens(alJSON.String)
	if price.Valid {
		v := int(price.Int64)
		p.PriceLevel = &v
	}
	json.NewEncoder(w).Encode(p)
}

// --- helpers ---

func parseJSONArray(js string) []string {
	if js == "" {
		return nil
	}
	var arr []string
	_ = json.Unmarshal([]byte(js), &arr)
	return arr
}
func parseJSONItems(js string) []string {
	if js == "" {
		return nil
	}
	var stub struct {
		Items []string `json:"items"`
	}
	_ = json.Unmarshal([]byte(js), &stub)
	return stub.Items
}
func parseVenueAllergens(js string) []string {
	if js == "" {
		return nil
	}
	var stub struct {
		VenueAllergens []string `json:"venue_allergens"`
	}
	_ = json.Unmarshal([]byte(js), &stub)
	return stub.VenueAllergens
}
func anyInLower(have []string, want []string) bool {
	lh := make([]string, len(have))
	for i, s := range have {
		lh[i] = strings.ToLower(s)
	}
	for _, w := range want {
		w = strings.ToLower(strings.TrimSpace(w))
		for _, h := range lh {
			if strings.Contains(h, w) {
				return true
			}
		}
	}
	return false
}
func containsAnyLower(have []string, want []string) bool { return anyInLower(have, want) }

func isAllergySafe(userAllergens, venueAllergens []string) bool {
	if len(userAllergens) == 0 {
		return true
	}
	lv := map[string]bool{}
	for _, a := range venueAllergens {
		lv[strings.ToLower(a)] = true
	}
	for _, ua := range userAllergens {
		if lv[strings.ToLower(ua)] {
			return false
		}
	}
	return true
}

func scorePlace(p Place, q string, cats []string, userAllergens []string) float64 {
	if !isAllergySafe(userAllergens, p.Allergens) {
		return -1.0 // hard reject
	}
	score := 0.0
	// text match
	if q != "" && anyInLower(p.MenuItems, []string{q}) {
		score += 2.0
	}
	if q != "" && containsAnyLower([]string{p.Name}, []string{q}) {
		score += 1.0
	}
	// category match
	if len(cats) > 0 && cats[0] != "" && anyInLower(p.Categories, cats) {
		score += 1.0
	}
	// distance (closer is better, cap at 10km)
	d := p.DistanceKm
	if d <= 0.5 {
		score += 2.0
	}
	elseIf := 0.0
	_ = elseIf
	if d > 0.5 && d <= 2.0 {
		score += 1.0
	}
	if d > 2.0 && d <= 5.0 {
		score += 0.5
	}
	// price (lower <= desired)
	if p.PriceLevel != nil {
		if *p.PriceLevel <= 1 {
			score += 1.0
		} else if *p.PriceLevel == 2 {
			score += 0.4
		}
	}
	// reviews
	score += clamp(float64(p.RatingAvg)/5.0, 0, 1) * 1.5
	score += clamp(math.Log(float64(p.RatingCount)+1)/math.Log(200+1), 0, 1) * 0.5
	return score
}

func clamp(x, a, b float64) float64 {
	if x < a {
		return a
	}
	if x > b {
		return b
	}
	return x
}

func haversine(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}
