//go:build stage2
// +build stage2

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
)

/*
CLI Contract (Stage 2: Cross-Referencing + Deduplication)
Shared flags:
  -run-id int      Required. Pipeline run identifier (start at 0, increment per new run).
  -input string    Optional. Stage 1 artifact path (default: runs/run_<run-id>_stage_1_discovery_raw_restaurants.json).
  -output string   Optional. Output artifact path (default: runs/run_<run-id>_stage_2_deduplicated_restaurants.json).

Stage-specific flags:
  (none right now; dedupe thresholds are fixed by spec).
*/

// Fixed by specification/user clarification: dedupe distance must be 50m and not env-configurable.
const dedupeDistanceMeters = 50

// Fixed by implementation policy: "highly similar name" threshold for Stage 2 matching.
const nameSimilarityThreshold = 0.86

type stage2Artifact struct {
	Stage                   string                `json:"stage"`
	RunID                   int                   `json:"run_id"`
	InputPath               string                `json:"input_path"`
	OutputPath              string                `json:"output_path"`
	DedupeDistanceMeters    int                   `json:"dedupe_distance_meters"`
	NameSimilarityThreshold float64               `json:"name_similarity_threshold"`
	MergePreference         string                `json:"merge_preference"`
	GeneratedAt             string                `json:"generated_at"`
	Summary                 stage2Summary         `json:"summary"`
	Restaurants             []canonicalRestaurant `json:"restaurants"`
	Warnings                []string              `json:"warnings,omitempty"`
	Notes                   []string              `json:"notes"`
}

type stage2Summary struct {
	InputRecords        int            `json:"input_records"`
	OutputRestaurants   int            `json:"output_restaurants"`
	MergedAwayRecords   int            `json:"merged_away_records"`
	DuplicateGroups     int            `json:"duplicate_groups"`
	DistanceComparisons int            `json:"distance_comparisons"`
	DuplicatePairs      int            `json:"duplicate_pairs"`
	SourceCounts        map[string]int `json:"source_counts"`
}

type stage1ArtifactInput struct {
	Stage       string             `json:"stage"`
	RunID       int                `json:"run_id"`
	Restaurants []stage1Restaurant `json:"restaurants"`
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

type coordinates struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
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

type edge struct {
	I        int
	J        int
	Evidence pairEvidence
}

func main() {
	runID := flag.Int("run-id", -1, "Pipeline run identifier")
	input := flag.String("input", "", "Stage 1 artifact path")
	output := flag.String("output", "", "Output artifact path")
	flag.Parse()

	if *runID < 0 {
		exitWithUsageError("run-id is required and must be >= 0")
	}
	if *input == "" {
		*input = fmt.Sprintf("runs/run_%d_stage_1_discovery_raw_restaurants.json", *runID)
	}
	if *output == "" {
		*output = fmt.Sprintf("runs/run_%d_stage_2_deduplicated_restaurants.json", *runID)
	}

	stage1Data, err := loadStage1(*input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load stage 1 input: %v\n", err)
		os.Exit(1)
	}

	warnings := make([]string, 0)
	if stage1Data.RunID != 0 && stage1Data.RunID != *runID {
		warnings = append(warnings, fmt.Sprintf("input run_id (%d) differs from Stage 2 run-id flag (%d)", stage1Data.RunID, *runID))
	}

	canonical, comparisons, duplicatePairs, duplicateGroups := deduplicate(stage1Data.Restaurants, *runID)

	sourceCounts := make(map[string]int)
	for _, r := range stage1Data.Restaurants {
		src := strings.TrimSpace(r.Source)
		if src == "" {
			src = "unknown"
		}
		sourceCounts[src]++
	}

	artifact := stage2Artifact{
		Stage:                   "stage_2_cross_reference_dedup",
		RunID:                   *runID,
		InputPath:               *input,
		OutputPath:              *output,
		DedupeDistanceMeters:    dedupeDistanceMeters,
		NameSimilarityThreshold: nameSimilarityThreshold,
		MergePreference:         "Prefer Google fields on conflicts while preserving source data from both APIs",
		GeneratedAt:             time.Now().Format(time.RFC3339),
		Summary: stage2Summary{
			InputRecords:        len(stage1Data.Restaurants),
			OutputRestaurants:   len(canonical),
			MergedAwayRecords:   len(stage1Data.Restaurants) - len(canonical),
			DuplicateGroups:     duplicateGroups,
			DistanceComparisons: comparisons,
			DuplicatePairs:      duplicatePairs,
			SourceCounts:        sourceCounts,
		},
		Restaurants: canonical,
		Warnings:    warnings,
		Notes: []string{
			"Duplicate decision requires BOTH conditions: name similarity above threshold and coordinates within fixed 50m.",
			"Google records are preferred for conflicting canonical fields; source-level data from all matched records is preserved.",
		},
	}

	if err := writeJSON(*output, artifact); err != nil {
		fmt.Fprintf(os.Stderr, "failed to write stage 2 artifact: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Stage 2 artifact written: %s\n", *output)
	fmt.Printf("Input records: %d | Output restaurants: %d | Merged away: %d\n",
		artifact.Summary.InputRecords, artifact.Summary.OutputRestaurants, artifact.Summary.MergedAwayRecords)
	fmt.Printf("Duplicate pairs: %d | Duplicate groups: %d\n", artifact.Summary.DuplicatePairs, artifact.Summary.DuplicateGroups)
}

func loadStage1(path string) (stage1ArtifactInput, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return stage1ArtifactInput{}, err
	}
	var parsed stage1ArtifactInput
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return stage1ArtifactInput{}, err
	}
	return parsed, nil
}

func deduplicate(records []stage1Restaurant, runID int) ([]canonicalRestaurant, int, int, int) {
	if len(records) == 0 {
		return nil, 0, 0, 0
	}

	uf := newUnionFind(len(records))
	edges := make([]edge, 0)
	comparisons := 0
	duplicatePairs := 0

	for i := 0; i < len(records); i++ {
		for j := i + 1; j < len(records); j++ {
			comparisons++
			ok, dist, sim := isLikelyDuplicate(records[i], records[j])
			if !ok {
				continue
			}

			duplicatePairs++
			uf.union(i, j)
			edges = append(edges, edge{
				I: i,
				J: j,
				Evidence: pairEvidence{
					LeftSource:        records[i].Source,
					LeftSourceID:      records[i].SourceID,
					LeftName:          records[i].Name,
					RightSource:       records[j].Source,
					RightSourceID:     records[j].SourceID,
					RightName:         records[j].Name,
					DistanceMeters:    round2(dist),
					NameSimilarity:    round4(sim),
					DuplicateDecision: "duplicate",
				},
			})
		}
	}

	clusters := make(map[int][]int)
	for i := range records {
		root := uf.find(i)
		clusters[root] = append(clusters[root], i)
	}

	clusterRoots := make([]int, 0, len(clusters))
	for root := range clusters {
		clusterRoots = append(clusterRoots, root)
	}
	sort.Ints(clusterRoots)

	canonical := make([]canonicalRestaurant, 0, len(clusterRoots))
	duplicateGroups := 0
	for idx, root := range clusterRoots {
		memberIndexes := clusters[root]
		if len(memberIndexes) > 1 {
			duplicateGroups++
		}

		sort.SliceStable(memberIndexes, func(i, j int) bool {
			left := records[memberIndexes[i]]
			right := records[memberIndexes[j]]
			lp, rp := sourcePriority(left.Source), sourcePriority(right.Source)
			if lp != rp {
				return lp < rp
			}
			if left.Name != right.Name {
				return left.Name < right.Name
			}
			return left.SourceID < right.SourceID
		})

		clusterRecords := make([]stage1Restaurant, 0, len(memberIndexes))
		indexSet := make(map[int]struct{}, len(memberIndexes))
		for _, recordIdx := range memberIndexes {
			clusterRecords = append(clusterRecords, records[recordIdx])
			indexSet[recordIdx] = struct{}{}
		}

		clusterEvidence := make([]pairEvidence, 0)
		for _, e := range edges {
			_, leftIn := indexSet[e.I]
			_, rightIn := indexSet[e.J]
			if leftIn && rightIn {
				clusterEvidence = append(clusterEvidence, e.Evidence)
			}
		}

		canonical = append(canonical, mergeCluster(clusterRecords, runID, idx+1, clusterEvidence))
	}

	return canonical, comparisons, duplicatePairs, duplicateGroups
}

func mergeCluster(records []stage1Restaurant, runID, clusterIndex int, evidence []pairEvidence) canonicalRestaurant {
	sorted := make([]stage1Restaurant, len(records))
	copy(sorted, records)
	sort.SliceStable(sorted, func(i, j int) bool {
		li, lj := sourcePriority(sorted[i].Source), sourcePriority(sorted[j].Source)
		if li != lj {
			return li < lj
		}
		if sorted[i].Name != sorted[j].Name {
			return sorted[i].Name < sorted[j].Name
		}
		return sorted[i].SourceID < sorted[j].SourceID
	})

	name := choosePreferredString(sorted, func(r stage1Restaurant) string { return r.Name }, preferAnySource)
	address := choosePreferredString(sorted, func(r stage1Restaurant) string { return r.Address }, preferAnySource)
	placeID := choosePreferredString(sorted, func(r stage1Restaurant) string { return r.PlaceID }, preferGoogleSource)
	fsqID := choosePreferredString(sorted, func(r stage1Restaurant) string { return r.FoursquareID }, preferFoursquareSource)
	websiteURL := choosePreferredString(sorted, func(r stage1Restaurant) string { return r.WebsiteURL }, preferAnySource)
	mapsURL := choosePreferredString(sorted, func(r stage1Restaurant) string { return r.MapsURL }, preferAnySource)
	businessStatus := choosePreferredString(sorted, func(r stage1Restaurant) string { return r.BusinessStatus }, preferGoogleSource)
	coords := choosePreferredCoordinates(sorted)

	allWebsiteURLs := make([]string, 0, len(sorted))
	allMapsURLs := make([]string, 0, len(sorted))
	menuLinks := make([]string, 0, 8)
	for _, r := range sorted {
		allWebsiteURLs = append(allWebsiteURLs, r.WebsiteURL)
		allMapsURLs = append(allMapsURLs, r.MapsURL)
		menuLinks = append(menuLinks, r.MenuLinks...)
	}
	allWebsiteURLs = uniqueStrings(allWebsiteURLs)
	allMapsURLs = uniqueStrings(allMapsURLs)
	menuLinks = uniqueStrings(menuLinks)

	menuMetadata := choosePreferredMap(sorted, func(r stage1Restaurant) map[string]any { return r.MenuMetadata }, preferAnySource)
	sources := uniqueStrings(extractSources(sorted))
	canonicalID := fmt.Sprintf("rest_%d_%04d", runID, clusterIndex)

	out := canonicalRestaurant{
		CanonicalID:    canonicalID,
		Name:           name,
		Coordinates:    coords,
		Address:        address,
		PlaceID:        placeID,
		FoursquareID:   fsqID,
		WebsiteURL:     websiteURL,
		MapsURL:        mapsURL,
		AllWebsiteURLs: allWebsiteURLs,
		AllMapsURLs:    allMapsURLs,
		MenuLinks:      menuLinks,
		MenuMetadata:   menuMetadata,
		BusinessStatus: businessStatus,
		SourceCount:    len(sorted),
		Sources:        sources,
		SourceRecords:  sorted,
		MergeEvidence:  evidence,
	}

	if len(out.AllWebsiteURLs) == 0 {
		out.AllWebsiteURLs = nil
	}
	if len(out.AllMapsURLs) == 0 {
		out.AllMapsURLs = nil
	}
	if len(out.MenuLinks) == 0 {
		out.MenuLinks = nil
	}
	if len(out.Sources) == 0 {
		out.Sources = nil
	}
	if len(out.MergeEvidence) == 0 {
		out.MergeEvidence = nil
	}

	return out
}

func extractSources(records []stage1Restaurant) []string {
	sources := make([]string, 0, len(records))
	for _, r := range records {
		sources = append(sources, strings.TrimSpace(r.Source))
	}
	return sources
}

type preferredSourceMode int

const (
	preferAnySource preferredSourceMode = iota
	preferGoogleSource
	preferFoursquareSource
)

func choosePreferredString(records []stage1Restaurant, getter func(stage1Restaurant) string, mode preferredSourceMode) string {
	for _, r := range records {
		if mode == preferGoogleSource && r.Source != "google_places" {
			continue
		}
		if mode == preferFoursquareSource && r.Source != "foursquare" {
			continue
		}
		if v := strings.TrimSpace(getter(r)); v != "" {
			return v
		}
	}
	if mode != preferAnySource {
		return choosePreferredString(records, getter, preferAnySource)
	}
	return ""
}

func choosePreferredMap(records []stage1Restaurant, getter func(stage1Restaurant) map[string]any, mode preferredSourceMode) map[string]any {
	for _, r := range records {
		if mode == preferGoogleSource && r.Source != "google_places" {
			continue
		}
		if mode == preferFoursquareSource && r.Source != "foursquare" {
			continue
		}
		v := getter(r)
		if len(v) > 0 {
			return v
		}
	}
	if mode != preferAnySource {
		return choosePreferredMap(records, getter, preferAnySource)
	}
	return nil
}

func choosePreferredCoordinates(records []stage1Restaurant) coordinates {
	for _, r := range records {
		if r.Source == "google_places" && !isZeroCoordinates(r.Coordinates) {
			return r.Coordinates
		}
	}
	for _, r := range records {
		if !isZeroCoordinates(r.Coordinates) {
			return r.Coordinates
		}
	}
	return coordinates{}
}

func sourcePriority(src string) int {
	switch strings.TrimSpace(src) {
	case "google_places":
		return 0
	case "foursquare":
		return 1
	default:
		return 2
	}
}

func isLikelyDuplicate(a, b stage1Restaurant) (bool, float64, float64) {
	dist := haversineMeters(a.Coordinates, b.Coordinates)
	if math.IsNaN(dist) || dist > dedupeDistanceMeters {
		return false, dist, 0
	}

	sim := nameSimilarity(a.Name, b.Name)
	if sim < nameSimilarityThreshold {
		return false, dist, sim
	}

	return true, dist, sim
}

func haversineMeters(a, b coordinates) float64 {
	if isZeroCoordinates(a) || isZeroCoordinates(b) {
		return math.NaN()
	}

	const earthRadiusMeters = 6371000.0
	lat1 := degreesToRadians(a.Lat)
	lng1 := degreesToRadians(a.Lng)
	lat2 := degreesToRadians(b.Lat)
	lng2 := degreesToRadians(b.Lng)

	dLat := lat2 - lat1
	dLng := lng2 - lng1
	x := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(x), math.Sqrt(1-x))
	return earthRadiusMeters * c
}

func isZeroCoordinates(c coordinates) bool {
	return c.Lat == 0 && c.Lng == 0
}

func degreesToRadians(v float64) float64 {
	return v * math.Pi / 180.0
}

func nameSimilarity(a, b string) float64 {
	na := normalizeName(a)
	nb := normalizeName(b)
	if na == "" || nb == "" {
		return 0
	}
	if na == nb {
		return 1
	}

	lev := levenshteinRatio(na, nb)
	jaccard := tokenJaccard(na, nb)
	best := math.Max(lev, jaccard)

	// Containment can happen on minor suffix/prefix differences ("cafe" vs "cafe grill").
	if (strings.Contains(na, nb) || strings.Contains(nb, na)) && minInt(len([]rune(na)), len([]rune(nb))) >= 6 {
		best = math.Max(best, 0.90)
	}

	return best
}

func normalizeName(v string) string {
	v = strings.ToLower(strings.TrimSpace(strings.ReplaceAll(v, "&", " and ")))
	if v == "" {
		return ""
	}

	var b strings.Builder
	b.Grow(len(v))
	lastWasSpace := false
	for _, r := range v {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(r)
			lastWasSpace = false
			continue
		}
		if !lastWasSpace {
			b.WriteRune(' ')
			lastWasSpace = true
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func levenshteinRatio(a, b string) float64 {
	ar := []rune(a)
	br := []rune(b)
	if len(ar) == 0 && len(br) == 0 {
		return 1
	}
	dist := levenshteinDistance(ar, br)
	maxLen := maxInt(len(ar), len(br))
	if maxLen == 0 {
		return 1
	}
	return 1 - float64(dist)/float64(maxLen)
}

func levenshteinDistance(a, b []rune) int {
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}

	prev := make([]int, len(b)+1)
	curr := make([]int, len(b)+1)
	for j := 0; j <= len(b); j++ {
		prev[j] = j
	}

	for i := 1; i <= len(a); i++ {
		curr[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}
			curr[j] = minInt(
				prev[j]+1,
				minInt(curr[j-1]+1, prev[j-1]+cost),
			)
		}
		prev, curr = curr, prev
	}
	return prev[len(b)]
}

func tokenJaccard(a, b string) float64 {
	aSet := make(map[string]struct{})
	bSet := make(map[string]struct{})
	for _, token := range strings.Fields(a) {
		aSet[token] = struct{}{}
	}
	for _, token := range strings.Fields(b) {
		bSet[token] = struct{}{}
	}
	if len(aSet) == 0 && len(bSet) == 0 {
		return 1
	}

	intersection := 0
	union := make(map[string]struct{}, len(aSet)+len(bSet))
	for token := range aSet {
		union[token] = struct{}{}
		if _, ok := bSet[token]; ok {
			intersection++
		}
	}
	for token := range bSet {
		union[token] = struct{}{}
	}

	if len(union) == 0 {
		return 0
	}
	return float64(intersection) / float64(len(union))
}

type unionFind struct {
	parent []int
	rank   []int
}

func newUnionFind(size int) *unionFind {
	uf := &unionFind{
		parent: make([]int, size),
		rank:   make([]int, size),
	}
	for i := range uf.parent {
		uf.parent[i] = i
	}
	return uf
}

func (uf *unionFind) find(x int) int {
	if uf.parent[x] != x {
		uf.parent[x] = uf.find(uf.parent[x])
	}
	return uf.parent[x]
}

func (uf *unionFind) union(a, b int) {
	rootA := uf.find(a)
	rootB := uf.find(b)
	if rootA == rootB {
		return
	}
	if uf.rank[rootA] < uf.rank[rootB] {
		uf.parent[rootA] = rootB
		return
	}
	if uf.rank[rootA] > uf.rank[rootB] {
		uf.parent[rootB] = rootA
		return
	}
	uf.parent[rootB] = rootA
	uf.rank[rootA]++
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

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
