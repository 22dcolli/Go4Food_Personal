//go:build stage1
// +build stage1

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

/*
CLI Contract (Stage 1: Restaurant Discovery)
Shared flags:
  -run-id int      Optional. If omitted, auto-assign from runs/run_id_counter.json (starts at 0, increments per new run).
  -output string   Optional. Output artifact path (default: runs/run_<run-id>_stage_1_discovery_raw_restaurants.json).

Stage-specific flags:
  -lat float             Required. Center latitude.
  -lng float             Required. Center longitude.
  -radius int            Required. Search radius in meters.
  -query string          Optional. Search query (default: restaurant).
  -google-pages int      Optional. Max Google Nearby Search pages to fetch (default: 3).
  -foursquare-limit int  Optional. Max Foursquare records to fetch (default: 50, max allowed by API is 50).
  -foursquare-api-version string Optional. Version header for new Foursquare Places API requests (default: 2025-06-17).
  -http-timeout-sec int  Optional. Per-request HTTP timeout in seconds (default: 20).
*/

type stage1Artifact struct {
	Stage         string              `json:"stage"`
	RunID         int                 `json:"run_id"`
	Query         string              `json:"query"`
	Lat           float64             `json:"lat"`
	Lng           float64             `json:"lng"`
	Radius        int                 `json:"radius"`
	OutputPath    string              `json:"output_path"`
	GeneratedAt   string              `json:"generated_at"`
	SourceSummary stage1SourceSummary `json:"source_summary"`
	Restaurants   []discoveredRecord  `json:"restaurants"`
	Warnings      []string            `json:"warnings,omitempty"`
	Notes         []string            `json:"notes"`
}

type stage1SourceSummary struct {
	GooglePlaces sourceSummary `json:"google_places"`
	Foursquare   sourceSummary `json:"foursquare"`
	TotalRecords int           `json:"total_records"`
	DurationMS   int64         `json:"duration_ms"`
}

type sourceSummary struct {
	Enabled     bool           `json:"enabled"`
	KeyEnvVar   string         `json:"key_env_var,omitempty"`
	ResultCount int            `json:"result_count"`
	Errors      []string       `json:"errors,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

type discoveredRecord struct {
	Source         string         `json:"source"`
	SourceID       string         `json:"source_id"`
	Name           string         `json:"name"`
	Coordinates    coordinates    `json:"coordinates"`
	Address        string         `json:"address,omitempty"`
	PlaceID        string         `json:"place_id,omitempty"`
	FoursquareID   string         `json:"foursquare_id,omitempty"`
	WebsiteURL     string         `json:"website_url,omitempty"`
	MapsURL        string         `json:"maps_url,omitempty"`
	MenuLinks      []string       `json:"menu_links,omitempty"`
	MenuMetadata   map[string]any `json:"menu_metadata,omitempty"`
	BusinessStatus string         `json:"business_status,omitempty"`
	SourceMetadata map[string]any `json:"source_metadata,omitempty"`
}

type coordinates struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type stage1Config struct {
	Lat                  float64
	Lng                  float64
	Radius               int
	Query                string
	RunID                int
	Output               string
	GooglePages          int
	FoursquareLimit      int
	FoursquareAPIVersion string
	HTTPTimeoutSec       int
}

type googleNearbyResponse struct {
	Status        string               `json:"status"`
	ErrorMessage  string               `json:"error_message"`
	Results       []googleNearbyResult `json:"results"`
	NextPageToken string               `json:"next_page_token"`
}

type googleNearbyResult struct {
	Name           string        `json:"name"`
	PlaceID        string        `json:"place_id"`
	BusinessStatus string        `json:"business_status"`
	Vicinity       string        `json:"vicinity"`
	Types          []string      `json:"types"`
	Geometry       googleGeom    `json:"geometry"`
	Photos         []googlePhoto `json:"photos"`
}

type googleDetailsResponse struct {
	Status       string              `json:"status"`
	ErrorMessage string              `json:"error_message"`
	Result       googleDetailsResult `json:"result"`
}

type googleDetailsResult struct {
	Name             string        `json:"name"`
	PlaceID          string        `json:"place_id"`
	FormattedAddress string        `json:"formatted_address"`
	Website          string        `json:"website"`
	URL              string        `json:"url"`
	BusinessStatus   string        `json:"business_status"`
	Types            []string      `json:"types"`
	Geometry         googleGeom    `json:"geometry"`
	Photos           []googlePhoto `json:"photos"`
}

type googleGeom struct {
	Location googleLocation `json:"location"`
}

type googleLocation struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type googlePhoto struct {
	PhotoReference string `json:"photo_reference"`
}

type foursquareSearchResponse struct {
	Results []foursquarePlace `json:"results"`
	Places  []foursquarePlace `json:"places"`
}

type foursquarePlace struct {
	FSQID      string               `json:"fsq_id"`
	FSQPlaceID string               `json:"fsq_place_id"`
	Name       string               `json:"name"`
	Location   foursquareLocation   `json:"location"`
	Geocodes   foursquareGeocodes   `json:"geocodes"`
	Latitude   float64              `json:"latitude"`
	Longitude  float64              `json:"longitude"`
	Website    string               `json:"website"`
	Link       string               `json:"link"`
	Menu       json.RawMessage      `json:"menu"`
	Categories []foursquareCategory `json:"categories"`
}

type foursquareLocation struct {
	FormattedAddress string `json:"formatted_address"`
	Address          string `json:"address"`
	Locality         string `json:"locality"`
	Region           string `json:"region"`
	Postcode         string `json:"postcode"`
	Country          string `json:"country"`
}

type foursquareGeocodes struct {
	Main foursquareLatLng `json:"main"`
}

type foursquareLatLng struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type foursquareCategory struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func main() {
	start := time.Now()

	runID := flag.Int("run-id", -1, "Pipeline run identifier")
	lat := flag.Float64("lat", 0, "Center latitude")
	lng := flag.Float64("lng", 0, "Center longitude")
	radius := flag.Int("radius", 0, "Search radius in meters")
	query := flag.String("query", "restaurant", "Search query")
	googlePages := flag.Int("google-pages", 3, "Max Google Nearby Search pages to fetch")
	foursquareLimit := flag.Int("foursquare-limit", 50, "Max Foursquare records to fetch")
	foursquareAPIVersion := flag.String("foursquare-api-version", "2025-06-17", "Version header for new Foursquare Places API requests")
	httpTimeoutSec := flag.Int("http-timeout-sec", 20, "Per-request HTTP timeout in seconds")
	output := flag.String("output", "", "Output artifact path")
	flag.Parse()

	if *radius <= 0 {
		exitWithUsageError("radius is required and must be > 0")
	}
	if *lat < -90 || *lat > 90 {
		exitWithUsageError("lat must be between -90 and 90")
	}
	if *lng < -180 || *lng > 180 {
		exitWithUsageError("lng must be between -180 and 180")
	}
	if *googlePages <= 0 {
		exitWithUsageError("google-pages must be > 0")
	}
	if *googlePages > 3 {
		exitWithUsageError("google-pages must be <= 3 (Google Nearby API page cap)")
	}
	if *foursquareLimit <= 0 || *foursquareLimit > 50 {
		exitWithUsageError("foursquare-limit must be between 1 and 50")
	}
	if strings.TrimSpace(*foursquareAPIVersion) == "" {
		exitWithUsageError("foursquare-api-version must be a non-empty date string")
	}
	if *httpTimeoutSec <= 0 {
		exitWithUsageError("http-timeout-sec must be > 0")
	}

	if err := loadDotEnvIfPresent(".env"); err != nil {
		fmt.Fprintf(os.Stderr, "failed reading .env: %v\n", err)
		os.Exit(1)
	}

	googleKey, googleEnvVar := firstSetEnv([]string{
		"GOOGLE_PLACES_API_KEY",
		"GOOGLE_MAPS_API_KEY",
		"GOOGLE_API_KEY",
		"GOOGLE_KEY",
	})
	foursquareKey, foursquareEnvVar := firstSetEnv([]string{
		"FOURSQUARE_API_KEY",
		"FOURSQUARE_KEY",
		"FOURSQUARE_TOKEN",
	})

	if googleKey == "" && foursquareKey == "" {
		fmt.Fprintln(os.Stderr, "missing API keys: set one Google key (GOOGLE_PLACES_API_KEY/GOOGLE_MAPS_API_KEY/GOOGLE_API_KEY) and one Foursquare key (FOURSQUARE_API_KEY/FOURSQUARE_KEY/FOURSQUARE_TOKEN)")
		os.Exit(1)
	}

	resolvedRunID, err := resolveRunID(*runID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to resolve run-id: %v\n", err)
		os.Exit(1)
	}

	cfg := stage1Config{
		Lat:                  *lat,
		Lng:                  *lng,
		Radius:               *radius,
		Query:                strings.TrimSpace(*query),
		RunID:                resolvedRunID,
		GooglePages:          *googlePages,
		FoursquareLimit:      *foursquareLimit,
		FoursquareAPIVersion: strings.TrimSpace(*foursquareAPIVersion),
		HTTPTimeoutSec:       *httpTimeoutSec,
	}
	if cfg.Query == "" {
		cfg.Query = "restaurant"
	}

	if *output == "" {
		cfg.Output = defaultStage1OutputPath(cfg.RunID)
	} else {
		cfg.Output = *output
	}

	client := &http.Client{Timeout: time.Duration(cfg.HTTPTimeoutSec) * time.Second}
	ctx := context.Background()
	warnings := make([]string, 0)

	googleSummary := sourceSummary{
		Enabled:   googleKey != "",
		KeyEnvVar: googleEnvVar,
		Metadata: map[string]any{
			"max_pages_requested": cfg.GooglePages,
		},
	}
	foursquareSummary := sourceSummary{
		Enabled:   foursquareKey != "",
		KeyEnvVar: foursquareEnvVar,
		Metadata: map[string]any{
			"limit_requested":       cfg.FoursquareLimit,
			"api_version_requested": cfg.FoursquareAPIVersion,
		},
	}

	records := make([]discoveredRecord, 0, 128)

	if googleKey == "" {
		warnings = append(warnings, "Google Places key not found; skipped Google discovery.")
	} else {
		googleRecords, pagesFetched, detailsCalls, detailsFailures, errs := discoverFromGoogle(ctx, client, cfg, googleKey)
		records = append(records, googleRecords...)
		googleSummary.ResultCount = len(googleRecords)
		googleSummary.Errors = append(googleSummary.Errors, errs...)
		googleSummary.Metadata["pages_fetched"] = pagesFetched
		googleSummary.Metadata["details_calls"] = detailsCalls
		googleSummary.Metadata["details_calls_succeeded"] = detailsCalls - detailsFailures
		if len(errs) > 0 {
			warnings = append(warnings, fmt.Sprintf("Google Places completed with %d warning(s).", len(errs)))
		}
	}

	if foursquareKey == "" {
		warnings = append(warnings, "Foursquare key not found; skipped Foursquare discovery.")
	} else {
		fsqRecords, errs, fsqMeta := discoverFromFoursquare(ctx, client, cfg, foursquareKey)
		records = append(records, fsqRecords...)
		foursquareSummary.ResultCount = len(fsqRecords)
		foursquareSummary.Errors = append(foursquareSummary.Errors, errs...)
		for k, v := range fsqMeta {
			foursquareSummary.Metadata[k] = v
		}
		if len(errs) > 0 {
			warnings = append(warnings, fmt.Sprintf("Foursquare completed with %d warning(s).", len(errs)))
		}
	}

	artifact := stage1Artifact{
		Stage:       "stage_1_discovery",
		RunID:       cfg.RunID,
		Query:       cfg.Query,
		Lat:         cfg.Lat,
		Lng:         cfg.Lng,
		Radius:      cfg.Radius,
		OutputPath:  cfg.Output,
		GeneratedAt: time.Now().Format(time.RFC3339),
		SourceSummary: stage1SourceSummary{
			GooglePlaces: googleSummary,
			Foursquare:   foursquareSummary,
			TotalRecords: len(records),
			DurationMS:   time.Since(start).Milliseconds(),
		},
		Restaurants: records,
		Warnings:    warnings,
		Notes: []string{
			"Stage 1 discovery uses Google Places + Foursquare and preserves source-level fields.",
			"Dedupe is intentionally not performed here; Stage 2 handles cross-referencing and deduplication.",
		},
	}

	if err := writeJSON(cfg.Output, artifact); err != nil {
		fmt.Fprintf(os.Stderr, "failed to write stage 1 artifact: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Stage 1 artifact written: %s\n", cfg.Output)
	fmt.Printf("Stage 1 run-id: %d\n", cfg.RunID)
	fmt.Printf("Google records: %d | Foursquare records: %d | Total: %d\n",
		artifact.SourceSummary.GooglePlaces.ResultCount,
		artifact.SourceSummary.Foursquare.ResultCount,
		artifact.SourceSummary.TotalRecords)
}

func writeJSON(outputPath string, v any) error {
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return err
	}

	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')

	return os.WriteFile(outputPath, raw, 0o644)
}

func exitWithUsageError(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	flag.Usage()
	os.Exit(2)
}

func loadDotEnvIfPresent(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}

	lines := strings.Split(string(raw), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "export ") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		val := strings.TrimSpace(v)
		if len(val) >= 2 {
			if (val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'') {
				val = val[1 : len(val)-1]
			}
		}
		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, val); err != nil {
				return err
			}
		}
	}
	return nil
}

func firstSetEnv(names []string) (string, string) {
	for _, name := range names {
		value := strings.TrimSpace(os.Getenv(name))
		if value != "" {
			return value, name
		}
	}
	return "", ""
}

func resolveRunID(flagRunID int) (int, error) {
	if flagRunID >= 0 {
		return flagRunID, nil
	}

	counterPath := filepath.Join("runs", "run_id_counter.json")
	type runCounter struct {
		NextRunID int `json:"next_run_id"`
	}

	if _, err := os.Stat(counterPath); os.IsNotExist(err) {
		initial := runCounter{NextRunID: 1}
		if err := writeJSON(counterPath, initial); err != nil {
			return -1, err
		}
		return 0, nil
	}

	raw, err := os.ReadFile(counterPath)
	if err != nil {
		return -1, err
	}

	var counter runCounter
	if err := json.Unmarshal(raw, &counter); err != nil {
		return -1, err
	}
	if counter.NextRunID < 0 {
		return -1, fmt.Errorf("invalid next_run_id in %s", counterPath)
	}

	current := counter.NextRunID
	counter.NextRunID++
	if err := writeJSON(counterPath, counter); err != nil {
		return -1, err
	}

	return current, nil
}

func defaultStage1OutputPath(runID int) string {
	return fmt.Sprintf("runs/run_%d_stage_1_discovery_raw_restaurants.json", runID)
}

func discoverFromGoogle(ctx context.Context, client *http.Client, cfg stage1Config, apiKey string) ([]discoveredRecord, int, int, int, []string) {
	records := make([]discoveredRecord, 0, 128)
	warnings := make([]string, 0)
	seen := make(map[string]struct{})
	detailsCache := make(map[string]googleDetailsResult)

	nextPageToken := ""
	pagesFetched := 0
	detailsCalls := 0
	detailsFailures := 0

	for page := 1; page <= cfg.GooglePages; page++ {
		if nextPageToken != "" {
			// Google page tokens typically need a short delay before becoming valid.
			if err := sleepWithContext(ctx, 2*time.Second); err != nil {
				warnings = append(warnings, fmt.Sprintf("google pagination wait interrupted: %v", err))
				break
			}
		}

		resp, err := fetchGoogleNearbyPage(ctx, client, cfg, apiKey, nextPageToken)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("google nearby page %d failed: %s", page, sanitizeErrorText(err.Error(), apiKey)))
			break
		}

		upperStatus := strings.ToUpper(resp.Status)
		if upperStatus == "ZERO_RESULTS" {
			break
		}
		if upperStatus == "INVALID_REQUEST" && nextPageToken != "" {
			// Token may not be ready yet; retry this page a few times.
			recovered := false
			for attempt := 1; attempt <= 3; attempt++ {
				if err := sleepWithContext(ctx, time.Duration(attempt)*time.Second); err != nil {
					break
				}
				resp, err = fetchGoogleNearbyPage(ctx, client, cfg, apiKey, nextPageToken)
				if err == nil && strings.ToUpper(resp.Status) != "INVALID_REQUEST" {
					recovered = true
					break
				}
			}
			if !recovered {
				warnings = append(warnings, fmt.Sprintf("google nearby page token was not ready after retries (page %d)", page))
				break
			}
			upperStatus = strings.ToUpper(resp.Status)
		}
		if upperStatus != "OK" {
			message := resp.Status
			if resp.ErrorMessage != "" {
				message = message + ": " + resp.ErrorMessage
			}
			warnings = append(warnings, fmt.Sprintf("google nearby page %d returned status %s", page, message))
			break
		}

		pagesFetched++

		for _, item := range resp.Results {
			if item.PlaceID == "" {
				continue
			}
			if _, exists := seen[item.PlaceID]; exists {
				continue
			}
			seen[item.PlaceID] = struct{}{}

			details := googleDetailsResult{}
			if cached, exists := detailsCache[item.PlaceID]; exists {
				details = cached
			} else {
				detailsCalls++
				full, err := fetchGoogleDetails(ctx, client, apiKey, item.PlaceID)
				if err != nil {
					detailsFailures++
					warnings = append(warnings, fmt.Sprintf("google details failed for place_id %s: %s", item.PlaceID, sanitizeErrorText(err.Error(), apiKey)))
				} else {
					details = full
					detailsCache[item.PlaceID] = full
				}
			}

			record := buildGoogleRecord(item, details)
			records = append(records, record)
		}

		if resp.NextPageToken == "" {
			break
		}
		nextPageToken = resp.NextPageToken
	}

	return records, pagesFetched, detailsCalls, detailsFailures, warnings
}

func fetchGoogleNearbyPage(ctx context.Context, client *http.Client, cfg stage1Config, apiKey, pageToken string) (googleNearbyResponse, error) {
	params := url.Values{}
	params.Set("location", fmt.Sprintf("%.7f,%.7f", cfg.Lat, cfg.Lng))
	params.Set("radius", strconv.Itoa(cfg.Radius))
	params.Set("keyword", cfg.Query)
	params.Set("type", "restaurant")
	params.Set("key", apiKey)
	if pageToken != "" {
		params.Set("pagetoken", pageToken)
	}

	endpoint := "https://maps.googleapis.com/maps/api/place/nearbysearch/json?" + params.Encode()
	resp := googleNearbyResponse{}
	err := executeJSONWithRetry(ctx, client, func() (*http.Request, error) {
		req, err := http.NewRequest(http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/json")
		return req, nil
	}, &resp)
	if err != nil {
		return googleNearbyResponse{}, err
	}

	return resp, nil
}

func fetchGoogleDetails(ctx context.Context, client *http.Client, apiKey, placeID string) (googleDetailsResult, error) {
	params := url.Values{}
	params.Set("place_id", placeID)
	params.Set("fields", "place_id,name,formatted_address,geometry,website,url,business_status,types,photos")
	params.Set("key", apiKey)
	endpoint := "https://maps.googleapis.com/maps/api/place/details/json?" + params.Encode()

	resp := googleDetailsResponse{}
	err := executeJSONWithRetry(ctx, client, func() (*http.Request, error) {
		req, err := http.NewRequest(http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/json")
		return req, nil
	}, &resp)
	if err != nil {
		return googleDetailsResult{}, err
	}
	if strings.ToUpper(resp.Status) != "OK" {
		message := resp.Status
		if resp.ErrorMessage != "" {
			message = message + ": " + resp.ErrorMessage
		}
		return googleDetailsResult{}, fmt.Errorf("google details status %s", message)
	}

	return resp.Result, nil
}

func buildGoogleRecord(nearby googleNearbyResult, details googleDetailsResult) discoveredRecord {
	coords := coordinates{
		Lat: nearby.Geometry.Location.Lat,
		Lng: nearby.Geometry.Location.Lng,
	}
	if details.Geometry.Location.Lat != 0 || details.Geometry.Location.Lng != 0 {
		coords = coordinates{
			Lat: details.Geometry.Location.Lat,
			Lng: details.Geometry.Location.Lng,
		}
	}

	name := nearby.Name
	if details.Name != "" {
		name = details.Name
	}

	address := nearby.Vicinity
	if details.FormattedAddress != "" {
		address = details.FormattedAddress
	}

	websiteURL := details.Website
	mapsURL := details.URL

	menuLinks := make([]string, 0, 2)
	if looksMenuRelatedURL(websiteURL) {
		menuLinks = append(menuLinks, websiteURL)
	}
	if looksMenuRelatedURL(mapsURL) {
		menuLinks = append(menuLinks, mapsURL)
	}
	menuLinks = uniqueStrings(menuLinks)

	photos := extractGooglePhotoReferences(details.Photos)
	if len(photos) == 0 {
		photos = extractGooglePhotoReferences(nearby.Photos)
	}

	menuMetadata := map[string]any{}
	if len(photos) > 0 {
		menuMetadata["photo_references"] = photos
	}
	types := details.Types
	if len(types) == 0 {
		types = nearby.Types
	}
	if len(types) > 0 {
		menuMetadata["google_types"] = types
	}

	status := details.BusinessStatus
	if status == "" {
		status = nearby.BusinessStatus
	}

	record := discoveredRecord{
		Source:         "google_places",
		SourceID:       nearby.PlaceID,
		Name:           name,
		Coordinates:    coords,
		Address:        address,
		PlaceID:        nearby.PlaceID,
		WebsiteURL:     websiteURL,
		MapsURL:        mapsURL,
		MenuLinks:      menuLinks,
		MenuMetadata:   menuMetadata,
		BusinessStatus: status,
		SourceMetadata: map[string]any{
			"types": types,
		},
	}

	if len(record.MenuMetadata) == 0 {
		record.MenuMetadata = nil
	}
	if len(record.SourceMetadata) == 0 {
		record.SourceMetadata = nil
	}

	return record
}

func extractGooglePhotoReferences(photos []googlePhoto) []string {
	out := make([]string, 0, len(photos))
	for _, photo := range photos {
		if strings.TrimSpace(photo.PhotoReference) == "" {
			continue
		}
		out = append(out, photo.PhotoReference)
	}
	return uniqueStrings(out)
}

func discoverFromFoursquare(ctx context.Context, client *http.Client, cfg stage1Config, apiKey string) ([]discoveredRecord, []string, map[string]any) {
	type strategy struct {
		Name          string
		BaseURL       string
		UseFields     bool
		HeaderBuilder func(apiKey, apiVersion string) map[string]string
	}

	strategies := []strategy{
		{
			Name:      "new_api_bearer",
			BaseURL:   "https://places-api.foursquare.com/places/search",
			UseFields: false,
			HeaderBuilder: func(key, version string) map[string]string {
				return map[string]string{
					"Accept":               "application/json",
					"X-Places-Api-Version": version,
					"Authorization":        "Bearer " + key,
				}
			},
		},
		{
			Name:      "new_api_key_header",
			BaseURL:   "https://places-api.foursquare.com/places/search",
			UseFields: false,
			HeaderBuilder: func(key, version string) map[string]string {
				return map[string]string{
					"Accept":               "application/json",
					"X-Places-Api-Version": version,
					"X-Places-Api-Key":     key,
				}
			},
		},
		{
			Name:      "legacy_v3_auth_header",
			BaseURL:   "https://api.foursquare.com/v3/places/search",
			UseFields: true,
			HeaderBuilder: func(key, _ string) map[string]string {
				return map[string]string{
					"Accept":        "application/json",
					"Authorization": key,
				}
			},
		},
	}

	warnings := make([]string, 0, len(strategies))
	metadata := map[string]any{
		"strategy_attempt_count": len(strategies),
	}

	for _, s := range strategies {
		endpoint := buildFoursquareSearchURL(cfg, s.BaseURL, s.UseFields)
		headers := s.HeaderBuilder(apiKey, cfg.FoursquareAPIVersion)

		resp := foursquareSearchResponse{}
		err := executeJSONWithRetry(ctx, client, func() (*http.Request, error) {
			req, err := http.NewRequest(http.MethodGet, endpoint, nil)
			if err != nil {
				return nil, err
			}
			for k, v := range headers {
				req.Header.Set(k, v)
			}
			return req, nil
		}, &resp)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("foursquare %s failed: %s", s.Name, sanitizeErrorText(err.Error(), apiKey)))
			continue
		}

		places := resp.Results
		resultContainer := "results"
		if len(places) == 0 && len(resp.Places) > 0 {
			places = resp.Places
			resultContainer = "places"
		}

		records := make([]discoveredRecord, 0, len(places))
		for _, item := range places {
			records = append(records, buildFoursquareRecord(item))
		}

		metadata["strategy_used"] = s.Name
		metadata["endpoint_used"] = s.BaseURL
		metadata["result_container"] = resultContainer
		metadata["fields_param_used"] = s.UseFields

		return records, warnings, metadata
	}

	metadata["strategy_used"] = "none_succeeded"
	return nil, warnings, metadata
}

func buildFoursquareSearchURL(cfg stage1Config, baseURL string, useFields bool) string {
	params := url.Values{}
	params.Set("ll", fmt.Sprintf("%.7f,%.7f", cfg.Lat, cfg.Lng))
	params.Set("radius", strconv.Itoa(cfg.Radius))
	params.Set("query", cfg.Query)
	params.Set("limit", strconv.Itoa(cfg.FoursquareLimit))
	params.Set("sort", "DISTANCE")
	if useFields {
		params.Set("fields", "fsq_id,name,location,geocodes,website,link,categories,menu")
	}
	return baseURL + "?" + params.Encode()
}

func buildFoursquareRecord(item foursquarePlace) discoveredRecord {
	menuLinks, menuMetadata := extractFoursquareMenuData(item)
	categories := make([]string, 0, len(item.Categories))
	for _, c := range item.Categories {
		if strings.TrimSpace(c.Name) != "" {
			categories = append(categories, c.Name)
		}
	}

	address := strings.TrimSpace(item.Location.FormattedAddress)
	if address == "" {
		address = strings.TrimSpace(strings.Join(nonEmptyStrings(
			item.Location.Address,
			item.Location.Locality,
			item.Location.Region,
			item.Location.Postcode,
			item.Location.Country,
		), ", "))
	}

	sourceID := strings.TrimSpace(item.FSQID)
	if sourceID == "" {
		sourceID = strings.TrimSpace(item.FSQPlaceID)
	}
	coords := coordinates{
		Lat: item.Geocodes.Main.Latitude,
		Lng: item.Geocodes.Main.Longitude,
	}
	if coords.Lat == 0 && coords.Lng == 0 {
		coords = coordinates{
			Lat: item.Latitude,
			Lng: item.Longitude,
		}
	}

	record := discoveredRecord{
		Source:       "foursquare",
		SourceID:     sourceID,
		Name:         item.Name,
		Coordinates:  coords,
		Address:      address,
		FoursquareID: sourceID,
		WebsiteURL:   item.Website,
		MapsURL:      item.Link,
		MenuLinks:    menuLinks,
		MenuMetadata: menuMetadata,
		SourceMetadata: map[string]any{
			"categories": categories,
		},
	}

	if len(record.MenuMetadata) == 0 {
		record.MenuMetadata = nil
	}
	if len(record.SourceMetadata) == 0 {
		record.SourceMetadata = nil
	}

	return record
}

func extractFoursquareMenuData(item foursquarePlace) ([]string, map[string]any) {
	menuLinks := make([]string, 0, 3)
	menuMetadata := make(map[string]any)

	if looksMenuRelatedURL(item.Website) {
		menuLinks = append(menuLinks, item.Website)
	}
	if looksMenuRelatedURL(item.Link) {
		menuLinks = append(menuLinks, item.Link)
	}

	if len(item.Menu) > 0 && string(item.Menu) != "null" {
		var raw any
		if err := json.Unmarshal(item.Menu, &raw); err == nil {
			menuMetadata["menu_raw"] = raw
			collectPotentialMenuLinks(raw, &menuLinks)
		}
	}

	menuLinks = uniqueStrings(menuLinks)
	return menuLinks, menuMetadata
}

func collectPotentialMenuLinks(v any, out *[]string) {
	switch typed := v.(type) {
	case map[string]any:
		for key, val := range typed {
			lower := strings.ToLower(key)
			if lower == "url" || lower == "link" || strings.Contains(lower, "menu") {
				if s, ok := val.(string); ok && strings.TrimSpace(s) != "" {
					*out = append(*out, s)
				}
			}
			collectPotentialMenuLinks(val, out)
		}
	case []any:
		for _, item := range typed {
			collectPotentialMenuLinks(item, out)
		}
	}
}

func looksMenuRelatedURL(raw string) bool {
	value := strings.ToLower(strings.TrimSpace(raw))
	if value == "" {
		return false
	}
	return strings.Contains(value, "menu")
}

func executeJSONWithRetry(ctx context.Context, client *http.Client, buildRequest func() (*http.Request, error), out any) error {
	const maxAttempts = 4

	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		req, err := buildRequest()
		if err != nil {
			return err
		}
		req = req.WithContext(ctx)

		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			if attempt < maxAttempts {
				if sleepErr := sleepWithContext(ctx, retryBackoff(attempt)); sleepErr != nil {
					return sleepErr
				}
				continue
			}
			break
		}

		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			lastErr = readErr
			if attempt < maxAttempts {
				if sleepErr := sleepWithContext(ctx, retryBackoff(attempt)); sleepErr != nil {
					return sleepErr
				}
				continue
			}
			break
		}

		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= http.StatusInternalServerError {
			lastErr = fmt.Errorf("status %d: %s", resp.StatusCode, truncateForError(body, 300))
			if attempt < maxAttempts {
				wait := retryBackoff(attempt)
				if retryAfter := strings.TrimSpace(resp.Header.Get("Retry-After")); retryAfter != "" {
					if seconds, convErr := strconv.Atoi(retryAfter); convErr == nil && seconds > 0 {
						wait = time.Duration(seconds) * time.Second
					}
				}
				if sleepErr := sleepWithContext(ctx, wait); sleepErr != nil {
					return sleepErr
				}
				continue
			}
			break
		}

		if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
			return fmt.Errorf("status %d: %s", resp.StatusCode, truncateForError(body, 300))
		}

		if out != nil {
			if err := json.Unmarshal(body, out); err != nil {
				return fmt.Errorf("response decode failed: %w", err)
			}
		}
		return nil
	}

	if lastErr == nil {
		lastErr = errors.New("request failed")
	}
	return fmt.Errorf("request failed after %d attempts: %w", maxAttempts, lastErr)
}

func retryBackoff(attempt int) time.Duration {
	// Linear backoff keeps request pacing predictable for API quotas.
	return time.Duration(attempt) * time.Second
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func truncateForError(raw []byte, max int) string {
	s := strings.TrimSpace(string(raw))
	if len(s) <= max {
		return s
	}
	return s[:max] + "...(truncated)"
}

func sanitizeErrorText(msg string, secrets ...string) string {
	cleaned := msg
	for _, secret := range secrets {
		if strings.TrimSpace(secret) == "" {
			continue
		}
		cleaned = strings.ReplaceAll(cleaned, secret, "<redacted>")
	}
	return cleaned
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, v := range values {
		trimmed := strings.TrimSpace(v)
		if trimmed == "" {
			continue
		}
		if _, exists := seen[trimmed]; exists {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	return out
}

func nonEmptyStrings(values ...string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
