//go:build stage3
// +build stage3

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
	"sort"
	"strings"
	"sync"
	"time"
)

/*
CLI Contract (Stage 3: Restaurant Activity Verification)
Shared flags:
  -run-id int      Required. Pipeline run identifier (start at 0, increment per new run).
  -input string    Optional. Stage 2 artifact path (default: runs/run_<run-id>_stage_2_deduplicated_restaurants.json).
  -output string   Optional. Output artifact path (default: runs/run_<run-id>_stage_3_activity_verification.json).

Stage-specific flags:
  -concurrency int       Optional. Number of restaurants to verify in parallel (default: 8).
  -max-restaurants int   Optional. Max restaurants to process from input order (default: 0, means all).
  -http-timeout-sec int  Optional. Per-request timeout in seconds for direct and ScraperAPI checks (default: 15).
*/

// Fixed by user clarification: hard-negative signals are considered but do not automatically override website reachability positives.
const hardNegativeAutoOverride = false

const defaultUserAgent = "Mozilla/5.0 (compatible; Go4FoodStage3/1.0; +https://example.local)"

var hardNegativeIndicators = []string{
	"permanently closed",
	"closed permanently",
	"closed for good",
	"out of business",
	"no longer in business",
}

var softNegativeIndicators = []string{
	"temporarily closed",
	"currently closed",
	"closed until further notice",
}

var positiveContentIndicators = []string{
	"menu",
	"order online",
	"online ordering",
	"hours",
	"reservations",
	"catering",
	"food",
	"restaurant",
}

type stage3Artifact struct {
	Stage                    string             `json:"stage"`
	RunID                    int                `json:"run_id"`
	InputPath                string             `json:"input_path"`
	OutputPath               string             `json:"output_path"`
	HardNegativeAutoOverride bool               `json:"hard_negative_auto_override"`
	GeneratedAt              string             `json:"generated_at"`
	Summary                  stage3Summary      `json:"summary"`
	Restaurants              []stage3Restaurant `json:"restaurants"`
	Warnings                 []string           `json:"warnings,omitempty"`
	Notes                    []string           `json:"notes"`
}

type stage3Summary struct {
	InputRestaurants             int            `json:"input_restaurants"`
	ProcessedRestaurants         int            `json:"processed_restaurants"`
	ActiveRestaurants            int            `json:"active_restaurants"`
	InactiveRestaurants          int            `json:"inactive_restaurants"`
	ReliablePositiveRestaurants  int            `json:"reliable_positive_restaurants"`
	HardNegativeRestaurants      int            `json:"hard_negative_restaurants"`
	ConflictingSignalRestaurants int            `json:"conflicting_signal_restaurants"`
	SignalCounts                 map[string]int `json:"signal_counts"`
}

type stage2ArtifactInput struct {
	Stage       string                `json:"stage"`
	RunID       int                   `json:"run_id"`
	Restaurants []canonicalRestaurant `json:"restaurants"`
}

type canonicalRestaurant struct {
	CanonicalID    string             `json:"canonical_id"`
	Name           string             `json:"name"`
	Coordinates    coordinates        `json:"coordinates"`
	Address        string             `json:"address,omitempty"`
	PlaceID        string             `json:"place_id,omitempty"`
	FoursquareID   string             `json:"foursquare_id,omitempty"`
	WebsiteURL     string             `json:"website_url,omitempty"`
	MapsURL        string             `json:"maps_url,omitempty"`
	AllWebsiteURLs []string           `json:"all_website_urls,omitempty"`
	AllMapsURLs    []string           `json:"all_maps_urls,omitempty"`
	MenuLinks      []string           `json:"menu_links,omitempty"`
	MenuMetadata   map[string]any     `json:"menu_metadata,omitempty"`
	BusinessStatus string             `json:"business_status,omitempty"`
	SourceCount    int                `json:"source_count"`
	Sources        []string           `json:"sources"`
	SourceRecords  []stage1Restaurant `json:"source_records"`
	MergeEvidence  []pairEvidence     `json:"merge_evidence,omitempty"`
}

type stage1Restaurant struct {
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

type pairEvidence struct {
	LeftSource        string  `json:"left_source"`
	LeftSourceID      string  `json:"left_source_id"`
	LeftName          string  `json:"left_name"`
	RightSource       string  `json:"right_source"`
	RightSourceID     string  `json:"right_source_id"`
	RightName         string  `json:"right_name"`
	DistanceMeters    float64 `json:"distance_meters"`
	NameSimilarity    float64 `json:"name_similarity"`
	DuplicateDecision string  `json:"duplicate_decision"`
}

type coordinates struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type stage3Restaurant struct {
	canonicalRestaurant
	Activity activityDecision `json:"activity"`
}

type activityDecision struct {
	IsActive                    bool             `json:"is_active"`
	DecisionReason              string           `json:"decision_reason"`
	WebsiteChecked              bool             `json:"website_checked"`
	ScraperAPIUsed              bool             `json:"scraperapi_used"`
	ReliablePositiveSignalCount int              `json:"reliable_positive_signal_count"`
	NegativeSignalCount         int              `json:"negative_signal_count"`
	HardNegativeSignalCount     int              `json:"hard_negative_signal_count"`
	HasConflictingSignals       bool             `json:"has_conflicting_signals"`
	Signals                     []activitySignal `json:"signals"`
	CheckedAt                   string           `json:"checked_at"`
}

type activitySignal struct {
	SignalType   string `json:"signal_type"`
	Status       string `json:"status"` // positive | negative | neutral | error
	Reliable     bool   `json:"reliable"`
	HardNegative bool   `json:"hard_negative"`
	Source       string `json:"source"`
	Detail       string `json:"detail"`
	Evidence     string `json:"evidence,omitempty"`
}

type verifierConfig struct {
	RunID          int
	InputPath      string
	OutputPath     string
	Concurrency    int
	MaxRestaurants int
	HTTPTimeoutSec int
}

type websiteCheckResult struct {
	URL              string
	StatusCode       int
	Body             string
	FetchError       error
	Attempted        bool
	ContentAvailable bool
}

type scraperAPIResult struct {
	URL          string
	StatusCode   int
	Body         string
	Err          error
	Attempted    bool
	UsedFallback bool
}

type verifyResult struct {
	Index      int
	Restaurant stage3Restaurant
	Warning    string
}

func main() {
	runID := flag.Int("run-id", -1, "Pipeline run identifier")
	input := flag.String("input", "", "Stage 2 artifact path")
	output := flag.String("output", "", "Output artifact path")
	concurrency := flag.Int("concurrency", 8, "Number of restaurants to verify in parallel")
	maxRestaurants := flag.Int("max-restaurants", 0, "Max restaurants to process (0 means all)")
	httpTimeoutSec := flag.Int("http-timeout-sec", 15, "Per-request timeout in seconds")
	flag.Parse()

	if *runID < 0 {
		exitWithUsageError("run-id is required and must be >= 0")
	}
	if *input == "" {
		*input = fmt.Sprintf("runs/run_%d_stage_2_deduplicated_restaurants.json", *runID)
	}
	if *output == "" {
		*output = fmt.Sprintf("runs/run_%d_stage_3_activity_verification.json", *runID)
	}
	if *concurrency <= 0 {
		exitWithUsageError("concurrency must be > 0")
	}
	if *httpTimeoutSec <= 0 {
		exitWithUsageError("http-timeout-sec must be > 0")
	}
	if *maxRestaurants < 0 {
		exitWithUsageError("max-restaurants must be >= 0")
	}

	cfg := verifierConfig{
		RunID:          *runID,
		InputPath:      *input,
		OutputPath:     *output,
		Concurrency:    *concurrency,
		MaxRestaurants: *maxRestaurants,
		HTTPTimeoutSec: *httpTimeoutSec,
	}

	if err := loadDotEnvIfPresent(".env"); err != nil {
		fmt.Fprintf(os.Stderr, "failed reading .env: %v\n", err)
		os.Exit(1)
	}

	stage2Data, err := loadStage2(cfg.InputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load stage 2 input: %v\n", err)
		os.Exit(1)
	}

	scraperKey, scraperKeyVar := firstSetEnv([]string{"SCRAPERAPI_KEY", "SCRAPER_API_KEY"})
	client := &http.Client{Timeout: time.Duration(cfg.HTTPTimeoutSec) * time.Second}

	restaurants := stage2Data.Restaurants
	if cfg.MaxRestaurants > 0 && cfg.MaxRestaurants < len(restaurants) {
		restaurants = restaurants[:cfg.MaxRestaurants]
	}

	verified, warnings := verifyRestaurants(restaurants, client, scraperKey, cfg.Concurrency)
	sort.SliceStable(verified, func(i, j int) bool {
		return verified[i].CanonicalID < verified[j].CanonicalID
	})

	summary := summarizeStage3(len(stage2Data.Restaurants), len(restaurants), verified)
	if scraperKey == "" {
		warnings = append(warnings, "SCRAPERAPI_KEY not found; scraper fallback skipped for all restaurants.")
	}
	if scraperKeyVar != "" {
		warnings = append(warnings, fmt.Sprintf("ScraperAPI key source: %s", scraperKeyVar))
	}
	if stage2Data.RunID != 0 && stage2Data.RunID != cfg.RunID {
		warnings = append(warnings, fmt.Sprintf("input run_id (%d) differs from Stage 3 run-id flag (%d)", stage2Data.RunID, cfg.RunID))
	}

	artifact := stage3Artifact{
		Stage:                    "stage_3_activity_verification",
		RunID:                    cfg.RunID,
		InputPath:                cfg.InputPath,
		OutputPath:               cfg.OutputPath,
		HardNegativeAutoOverride: hardNegativeAutoOverride,
		GeneratedAt:              time.Now().Format(time.RFC3339),
		Summary:                  summary,
		Restaurants:              verified,
		Warnings:                 warnings,
		Notes: []string{
			"Restaurant is marked active only if at least one reliable positive signal is present.",
			"Hard negative indicators are captured and considered, but they do not auto-override reliable website reachability positives.",
		},
	}

	if err := writeJSON(cfg.OutputPath, artifact); err != nil {
		fmt.Fprintf(os.Stderr, "failed to write stage 3 artifact: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Stage 3 artifact written: %s\n", cfg.OutputPath)
	fmt.Printf("Processed: %d | Active: %d | Inactive: %d\n",
		artifact.Summary.ProcessedRestaurants,
		artifact.Summary.ActiveRestaurants,
		artifact.Summary.InactiveRestaurants)
}

func verifyRestaurants(restaurants []canonicalRestaurant, client *http.Client, scraperKey string, concurrency int) ([]stage3Restaurant, []string) {
	if len(restaurants) == 0 {
		return nil, nil
	}

	jobs := make(chan int)
	results := make(chan verifyResult, len(restaurants))
	ctx := context.Background()

	workerCount := concurrency
	if workerCount > len(restaurants) {
		workerCount = len(restaurants)
	}

	var wg sync.WaitGroup
	for w := 0; w < workerCount; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				item := restaurants[idx]
				verified, warn := verifySingleRestaurant(ctx, client, item, scraperKey)
				results <- verifyResult{
					Index:      idx,
					Restaurant: verified,
					Warning:    warn,
				}
			}
		}()
	}

	for i := range restaurants {
		jobs <- i
	}
	close(jobs)

	wg.Wait()
	close(results)

	out := make([]stage3Restaurant, len(restaurants))
	warnings := make([]string, 0)
	for res := range results {
		out[res.Index] = res.Restaurant
		if strings.TrimSpace(res.Warning) != "" {
			warnings = append(warnings, res.Warning)
		}
	}
	return out, warnings
}

func verifySingleRestaurant(ctx context.Context, client *http.Client, rest canonicalRestaurant, scraperKey string) (stage3Restaurant, string) {
	signals := make([]activitySignal, 0, 8)
	var warning string

	googleStatusSignal := evaluateGoogleStatus(rest.BusinessStatus)
	if googleStatusSignal != nil {
		signals = append(signals, *googleStatusSignal)
	}

	websiteURLs := buildWebsiteCandidates(rest)
	var directResult websiteCheckResult
	if len(websiteURLs) > 0 {
		directResult = tryDirectWebsite(ctx, client, websiteURLs)
		if directResult.Attempted {
			signals = append(signals, evaluateDirectWebsiteSignal(directResult)...)
		}
	}

	shouldTryScraper := false
	if len(websiteURLs) > 0 {
		if !hasReliablePositiveSignal(signals) {
			shouldTryScraper = true
		}
	}

	scraperUsed := false
	if shouldTryScraper && strings.TrimSpace(scraperKey) != "" {
		scraperUsed = true
		scraper := tryScraperAPI(ctx, client, websiteURLs, scraperKey)
		signals = append(signals, evaluateScraperSignals(scraper, scraperKey)...)
	}
	if shouldTryScraper && strings.TrimSpace(scraperKey) == "" {
		warning = fmt.Sprintf("restaurant %s (%s): scraper fallback needed but SCRAPERAPI_KEY missing", rest.CanonicalID, rest.Name)
	}

	decision := decideActivity(signals, directResult.Attempted, scraperUsed)
	verified := stage3Restaurant{
		canonicalRestaurant: rest,
		Activity:            decision,
	}
	return verified, warning
}

func evaluateGoogleStatus(status string) *activitySignal {
	s := strings.ToUpper(strings.TrimSpace(status))
	if s == "" {
		return nil
	}
	switch s {
	case "OPERATIONAL":
		return &activitySignal{
			SignalType: "google_business_status",
			Status:     "positive",
			Reliable:   true,
			Source:     "google_places",
			Detail:     "Google business status indicates operational",
			Evidence:   s,
		}
	case "CLOSED_PERMANENTLY":
		return &activitySignal{
			SignalType:   "google_business_status",
			Status:       "negative",
			Reliable:     true,
			HardNegative: true,
			Source:       "google_places",
			Detail:       "Google business status indicates permanently closed",
			Evidence:     s,
		}
	case "CLOSED_TEMPORARILY":
		return &activitySignal{
			SignalType: "google_business_status",
			Status:     "negative",
			Reliable:   true,
			Source:     "google_places",
			Detail:     "Google business status indicates temporarily closed",
			Evidence:   s,
		}
	default:
		return &activitySignal{
			SignalType: "google_business_status",
			Status:     "neutral",
			Reliable:   false,
			Source:     "google_places",
			Detail:     "Google business status present but unrecognized",
			Evidence:   s,
		}
	}
}

func tryDirectWebsite(ctx context.Context, client *http.Client, candidates []string) websiteCheckResult {
	var lastFailure websiteCheckResult
	triedAny := false

	for _, rawURL := range candidates {
		target := normalizeURL(rawURL)
		if target == "" {
			continue
		}
		triedAny = true

		result := websiteCheckResult{
			URL:       target,
			Attempted: true,
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			result.FetchError = err
			return result
		}
		req.Header.Set("User-Agent", defaultUserAgent)
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

		resp, err := client.Do(req)
		if err != nil {
			result.FetchError = err
			lastFailure = result
			continue
		}

		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 300_000))
		resp.Body.Close()
		result.StatusCode = resp.StatusCode
		if readErr != nil {
			result.FetchError = readErr
			lastFailure = result
			continue
		}

		result.Body = string(body)
		result.ContentAvailable = len(strings.TrimSpace(result.Body)) > 0

		// Keep searching only when this candidate clearly failed and alternatives exist.
		if result.StatusCode >= 200 && result.StatusCode < 400 {
			return result
		}

		lastFailure = result
	}
	if triedAny {
		return lastFailure
	}
	return websiteCheckResult{Attempted: false}
}

func evaluateDirectWebsiteSignal(result websiteCheckResult) []activitySignal {
	if !result.Attempted {
		return nil
	}

	out := make([]activitySignal, 0, 4)
	if result.FetchError != nil {
		out = append(out, activitySignal{
			SignalType: "website_http",
			Status:     "error",
			Reliable:   false,
			Source:     "website",
			Detail:     "Direct website fetch failed",
			Evidence:   result.FetchError.Error(),
		})
		return out
	}

	if result.StatusCode >= 200 && result.StatusCode < 400 {
		out = append(out, activitySignal{
			SignalType: "website_http",
			Status:     "positive",
			Reliable:   true,
			Source:     "website",
			Detail:     "Website responded successfully",
			Evidence:   fmt.Sprintf("%s status=%d", result.URL, result.StatusCode),
		})
	} else {
		out = append(out, activitySignal{
			SignalType: "website_http",
			Status:     "negative",
			Reliable:   true,
			Source:     "website",
			Detail:     "Website responded with error status",
			Evidence:   fmt.Sprintf("%s status=%d", result.URL, result.StatusCode),
		})
	}

	if result.ContentAvailable {
		out = append(out, contentSignals("website_content", "website", result.Body)...)
	}
	return out
}

func tryScraperAPI(ctx context.Context, client *http.Client, candidates []string, apiKey string) scraperAPIResult {
	var last scraperAPIResult
	tried := false

	for idx, rawURL := range candidates {
		targetURL := normalizeURL(rawURL)
		if targetURL == "" {
			continue
		}
		tried = true

		result := scraperAPIResult{
			URL:          targetURL,
			Attempted:    true,
			UsedFallback: idx > 0,
		}

		scraperURL := buildScraperAPIURL(targetURL, apiKey)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, scraperURL, nil)
		if err != nil {
			result.Err = fmt.Errorf("%s", sanitizeErrorText(err.Error(), apiKey, url.QueryEscape(apiKey)))
			last = result
			continue
		}
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
		req.Header.Set("User-Agent", defaultUserAgent)

		resp, err := client.Do(req)
		if err != nil {
			result.Err = fmt.Errorf("%s", sanitizeErrorText(err.Error(), apiKey, url.QueryEscape(apiKey)))
			last = result
			continue
		}

		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 300_000))
		resp.Body.Close()
		result.StatusCode = resp.StatusCode
		if readErr != nil {
			result.Err = fmt.Errorf("%s", sanitizeErrorText(readErr.Error(), apiKey, url.QueryEscape(apiKey)))
			last = result
			continue
		}

		result.Body = string(body)
		if result.StatusCode >= 200 && result.StatusCode < 400 {
			return result
		}

		last = result
	}

	if tried {
		return last
	}
	return scraperAPIResult{Attempted: false}
}

func evaluateScraperSignals(result scraperAPIResult, apiKey string) []activitySignal {
	if !result.Attempted {
		return nil
	}

	out := make([]activitySignal, 0, 4)
	if result.Err != nil {
		detail := "ScraperAPI fetch failed"
		if result.UsedFallback {
			detail = "ScraperAPI fetch failed after trying fallback URL candidate"
		}
		out = append(out, activitySignal{
			SignalType: "scraperapi_http",
			Status:     "error",
			Reliable:   false,
			Source:     "scraperapi",
			Detail:     detail,
			Evidence:   sanitizeErrorText(result.Err.Error(), apiKey, url.QueryEscape(apiKey)),
		})
		return out
	}

	if result.StatusCode >= 200 && result.StatusCode < 400 {
		out = append(out, activitySignal{
			SignalType: "scraperapi_http",
			Status:     "positive",
			Reliable:   true,
			Source:     "scraperapi",
			Detail:     "ScraperAPI returned successful response",
			Evidence:   fmt.Sprintf("%s status=%d", result.URL, result.StatusCode),
		})
	} else {
		out = append(out, activitySignal{
			SignalType: "scraperapi_http",
			Status:     "negative",
			Reliable:   true,
			Source:     "scraperapi",
			Detail:     "ScraperAPI returned error status",
			Evidence:   fmt.Sprintf("%s status=%d", result.URL, result.StatusCode),
		})
	}

	out = append(out, contentSignals("scraperapi_content", "scraperapi", result.Body)...)
	return out
}

func contentSignals(signalType, source, body string) []activitySignal {
	lower := strings.ToLower(body)
	out := make([]activitySignal, 0, 3)

	for _, phrase := range hardNegativeIndicators {
		if strings.Contains(lower, phrase) {
			out = append(out, activitySignal{
				SignalType:   signalType,
				Status:       "negative",
				Reliable:     true,
				HardNegative: true,
				Source:       source,
				Detail:       "Hard negative indicator found in content",
				Evidence:     phrase,
			})
		}
	}
	for _, phrase := range softNegativeIndicators {
		if strings.Contains(lower, phrase) {
			out = append(out, activitySignal{
				SignalType: "content_status_indicator",
				Status:     "negative",
				Reliable:   false,
				Source:     source,
				Detail:     "Soft negative indicator found in content",
				Evidence:   phrase,
			})
		}
	}

	foundPositive := ""
	for _, phrase := range positiveContentIndicators {
		if strings.Contains(lower, phrase) {
			foundPositive = phrase
			break
		}
	}
	if foundPositive != "" {
		out = append(out, activitySignal{
			SignalType: signalType,
			Status:     "positive",
			Reliable:   false,
			Source:     source,
			Detail:     "Menu/activity indicator found in content",
			Evidence:   foundPositive,
		})
	}

	if len(out) == 0 {
		out = append(out, activitySignal{
			SignalType: signalType,
			Status:     "neutral",
			Reliable:   false,
			Source:     source,
			Detail:     "No strong activity indicators found in content",
		})
	}

	return out
}

func decideActivity(signals []activitySignal, websiteChecked, scraperUsed bool) activityDecision {
	reliablePositives := 0
	negatives := 0
	hardNegatives := 0
	hasAnyPositive := false

	for _, s := range signals {
		if s.Status == "positive" {
			hasAnyPositive = true
		}
		if s.Status == "positive" && s.Reliable {
			reliablePositives++
		}
		if s.Status == "negative" {
			negatives++
			if s.HardNegative {
				hardNegatives++
			}
		}
	}

	isActive := reliablePositives > 0
	hasConflict := reliablePositives > 0 && hardNegatives > 0
	reason := "inactive because no reliable positive activity signal was found"
	if isActive && hasConflict {
		reason = "active due to reliable positive signal(s); hard negative indicators were present but did not auto-override"
	} else if isActive {
		reason = "active due to reliable positive signal(s)"
	} else if hardNegatives > 0 {
		reason = "inactive: hard negative indicators present and no reliable positive signals"
	} else if hasAnyPositive {
		reason = "inactive: only weak positive indicators found, none classified as reliable"
	}

	return activityDecision{
		IsActive:                    isActive,
		DecisionReason:              reason,
		WebsiteChecked:              websiteChecked,
		ScraperAPIUsed:              scraperUsed,
		ReliablePositiveSignalCount: reliablePositives,
		NegativeSignalCount:         negatives,
		HardNegativeSignalCount:     hardNegatives,
		HasConflictingSignals:       hasConflict,
		Signals:                     signals,
		CheckedAt:                   time.Now().Format(time.RFC3339),
	}
}

func hasReliablePositiveSignal(signals []activitySignal) bool {
	for _, s := range signals {
		if s.Status == "positive" && s.Reliable {
			return true
		}
	}
	return false
}

func summarizeStage3(totalInput, processed int, restaurants []stage3Restaurant) stage3Summary {
	summary := stage3Summary{
		InputRestaurants:     totalInput,
		ProcessedRestaurants: processed,
		SignalCounts:         map[string]int{},
	}

	for _, r := range restaurants {
		if r.Activity.IsActive {
			summary.ActiveRestaurants++
		} else {
			summary.InactiveRestaurants++
		}
		if r.Activity.ReliablePositiveSignalCount > 0 {
			summary.ReliablePositiveRestaurants++
		}
		if r.Activity.HardNegativeSignalCount > 0 {
			summary.HardNegativeRestaurants++
		}
		if r.Activity.HasConflictingSignals {
			summary.ConflictingSignalRestaurants++
		}
		for _, s := range r.Activity.Signals {
			key := s.SignalType + ":" + s.Status
			summary.SignalCounts[key]++
		}
	}

	return summary
}

func loadStage2(path string) (stage2ArtifactInput, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return stage2ArtifactInput{}, err
	}
	var parsed stage2ArtifactInput
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return stage2ArtifactInput{}, err
	}
	return parsed, nil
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

func normalizeURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(s), "http://") || strings.HasPrefix(strings.ToLower(s), "https://") {
		return s
	}
	return "https://" + s
}

func buildWebsiteCandidates(rest canonicalRestaurant) []string {
	base := uniqueStrings(append([]string{rest.WebsiteURL}, rest.AllWebsiteURLs...))
	expanded := make([]string, 0, len(base)*3)

	for _, raw := range base {
		normalized := normalizeURL(raw)
		if normalized == "" {
			continue
		}
		expanded = append(expanded, normalized)
		expanded = append(expanded, genericURLFallbacks(normalized)...)
		expanded = append(expanded, arbysURLFallbacks(normalized)...)
	}

	// Menu links can occasionally be the only resolvable entry point.
	for _, raw := range rest.MenuLinks {
		normalized := normalizeURL(raw)
		if normalized != "" {
			expanded = append(expanded, normalized)
		}
	}

	return uniqueStrings(expanded)
}

func genericURLFallbacks(raw string) []string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil
	}

	path := parsed.EscapedPath()
	if strings.HasSuffix(strings.ToLower(path), ".html") {
		trimmed := strings.TrimSuffix(path, ".html")
		if trimmed != "" {
			return []string{
				parsed.Scheme + "://" + parsed.Host + trimmed,
				parsed.Scheme + "://" + parsed.Host + trimmed + "/",
			}
		}
	}
	return nil
}

func arbysURLFallbacks(raw string) []string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return nil
	}
	host := strings.ToLower(parsed.Host)
	if !strings.Contains(host, "arbys.com") {
		return nil
	}

	path := parsed.EscapedPath()
	path = strings.TrimSuffix(path, ".html")
	if path == "" {
		return nil
	}

	candidates := make([]string, 0, 5)
	if strings.Contains(host, "locations.arbys.com") {
		// Legacy host fallback: map to current www.arbys.com location paths.
		p := path
		if !strings.HasPrefix(strings.ToLower(p), "/locations/") {
			p = "/locations" + p
		}
		candidates = append(candidates, "https://www.arbys.com"+p)
		candidates = append(candidates, strings.TrimSuffix("https://www.arbys.com"+p, "/")+"/")

		// City-level fallback: /locations/us/<state>/<city>/
		segments := strings.Split(strings.Trim(p, "/"), "/")
		if len(segments) >= 4 && strings.EqualFold(segments[0], "locations") && strings.EqualFold(segments[1], "us") {
			cityPath := "/" + strings.Join(segments[:4], "/") + "/"
			candidates = append(candidates, "https://www.arbys.com"+cityPath)
		}
	}

	if strings.Contains(host, "www.arbys.com") {
		candidates = append(candidates, raw)
	}

	return uniqueStrings(candidates)
}

func buildScraperAPIURL(targetURL, apiKey string) string {
	params := url.Values{}
	params.Set("api_key", apiKey)
	params.Set("url", targetURL)
	params.Set("render", "true")
	params.Set("country_code", "us")
	return "https://api.scraperapi.com/?" + params.Encode()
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

func exitWithUsageError(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	flag.Usage()
	os.Exit(2)
}
