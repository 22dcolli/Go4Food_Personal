/*
REFERENCES

React
- React Hooks:
  https://react.dev/reference/react/hooks

React Router
- useSearchParams:
  https://reactrouter.com/api/hooks/useSearchParams
- useNavigate:
  https://reactrouter.com/api/hooks/useNavigate

Browser APIs
- sessionStorage:
  https://developer.mozilla.org/en-US/docs/Web/API/Window/sessionStorage
- URLSearchParams:
  https://developer.mozilla.org/en-US/docs/Web/API/URLSearchParams
- Geolocation API:
  https://developer.mozilla.org/en-US/docs/Web/API/Geolocation_API
- getCurrentPosition():
  https://developer.mozilla.org/en-US/docs/Web/API/Geolocation/getCurrentPosition

JavaScript / Sorting
- Array.prototype.sort():
  https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/sort
*/


import { useEffect, useMemo, useRef, useState } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import '../App.css';
import { searchFood } from '../api/client';
import Hamburger from '../components/Hamburger';
import SettingsSidebar from '../components/SettingsSidebar';
import ResultCard from '../components/ResultCard';
import MapView from '../components/MapView';
import { FaArrowCircleUp } from 'react-icons/fa';

// This keeps all result sorting in one place
// That way the list, the map, and the default selected item all use the same order
function sortResultsList(results, sortBy) {
  const copy = [...results];

  if (sortBy === 'distance') {
    copy.sort((a, b) => {
      // If distance is missing, push that result to the bottom
      const aVal =
        a.distance_miles == null || a.distance_miles < 0
          ? Number.MAX_SAFE_INTEGER
          : a.distance_miles;
      const bVal =
        b.distance_miles == null || b.distance_miles < 0
          ? Number.MAX_SAFE_INTEGER
          : b.distance_miles;
      return aVal - bVal;
    });
  } else if (sortBy === 'price') {
    const parsePrice = (value) => {
      if (!value) return Number.MAX_SAFE_INTEGER;

      const numeric = Number(String(value).replace(/[^0-9.]/g, ''));
      return Number.isNaN(numeric) ? Number.MAX_SAFE_INTEGER : numeric;
    };

    copy.sort((a, b) => parsePrice(a.price) - parsePrice(b.price));
  } else if (sortBy === 'name') {
    copy.sort((a, b) => a.name.localeCompare(b.name));
  } else {
    // Default sort is relevance from the backend
    copy.sort((a, b) => b.match_score - a.match_score);
  }

  return copy;
}

function ResultsPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const navigate = useNavigate();

  // Save the page state so refresh/back/forward does not wipe everything out
  const persistedResultsState = (() => {
    try {
      const saved = sessionStorage.getItem('resultsPageState');
      return saved ? JSON.parse(saved) : null;
    } catch {
      return null;
    }
  })();

  const initialQuery = searchParams.get('q') || persistedResultsState?.item || '';
  const initialDistance = Number(
    searchParams.get('distance') ?? persistedResultsState?.distance ?? 10
  );
  const initialPrice = Number(
    searchParams.get('price') ?? persistedResultsState?.price ?? 30
  );
  const initialFilters = (() => {
    try {
      const urlAllergens = searchParams.getAll('allergens');
      const stored = persistedResultsState?.filters ?? JSON.parse(sessionStorage.getItem('filters') || '{}');
      const startingFilters = { ...stored };

      urlAllergens.forEach((allergen) => {
        if (allergen) {
          startingFilters[allergen] = true;
        }
      });

      return startingFilters;
    } catch {
      return persistedResultsState?.filters || {};
    }
  })();

  // inputValue is what the user is typing right now
  // item is the actual search we have officially submitted
  // Keeping them separate stops the page from searching on every single key press
  const [inputValue, setInputValue] = useState(initialQuery);
  const [item, setItem] = useState(initialQuery);
  const [distance, setDistance] = useState(initialDistance);
  const [price, setPrice] = useState(initialPrice);
  const [appliedDistance, setAppliedDistance] = useState(initialDistance);
  const [appliedPrice, setAppliedPrice] = useState(initialPrice);
  const [filters, setFilters] = useState(initialFilters);
  const [appliedFilters, setAppliedFilters] = useState(initialFilters);

  const [results, setResults] = useState(persistedResultsState?.results || []);
  const [selectedId, setSelectedId] = useState(
    persistedResultsState?.selectedId || null
  );
  const [hoveredId, setHoveredId] = useState(null);
  const [sortBy, setSortBy] = useState(persistedResultsState?.sortBy || 'relevance');
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [mobileView, setMobileView] = useState('list');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  // Save the user's location for this browser session so we do not keep asking for it
  const [coords, setCoords] = useState(() => {
    try {
      const saved = sessionStorage.getItem('userCoords');
      return saved ? JSON.parse(saved) : { lat: null, lon: null };
    } catch {
      return { lat: null, lon: null };
    }
  });

  // Keep references to cards so we can scroll the selected one into view
  const cardRefs = useRef({});
  const latestRequestRef = useRef(0);
  const userLat = coords?.lat ?? null;
  const userLon = coords?.lon ?? null;

  useEffect(() => {
    const saved = sessionStorage.getItem('resultsPageState');

    // If the URL is missing the search term but we have saved state,
    // restore the URL so the page and URL stay in sync
    if (!searchParams.get('q') && saved) {
      try {
        const parsed = JSON.parse(saved);
        if (parsed?.item) {
          setSearchParams(
            new URLSearchParams({
              q: parsed.item,
              distance: String(parsed.distance ?? 10),
              price: String(parsed.price ?? 30),
            }),
            { replace: true }
          );
        }
      } catch {
        // ignore bad saved data
      }
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    // If we already have location, do nothing
    if (userLat != null && userLon != null) return;

    if (!navigator.geolocation) return;

    navigator.geolocation.getCurrentPosition(
      (position) => {
        const nextCoords = {
          lat: position.coords.latitude,
          lon: position.coords.longitude,
        };
        setCoords((current) =>
          current?.lat === nextCoords.lat && current?.lon === nextCoords.lon
            ? current
            : nextCoords
        );
        sessionStorage.setItem('userCoords', JSON.stringify(nextCoords));
      },
      () => {
        // Leave coords empty if location fails or is denied
        setCoords((current) =>
          current?.lat == null && current?.lon == null
            ? current
            : { lat: null, lon: null }
        );
      }
    );
  }, [userLat, userLon]);

  useEffect(() => {
    if (!item.trim()) {
      latestRequestRef.current += 1;
      setLoading(false);
      setError('');
      setResults([]);
      setSelectedId(null);
      return;
    }

    // Search only when the submitted query or applied filters change
    const requestId = latestRequestRef.current + 1;
    latestRequestRef.current = requestId;

    fetchResults(userLat, userLon, requestId);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [item, appliedDistance, appliedPrice, appliedFilters, userLat, userLon]);

  async function fetchResults(lat, lon, requestId) {
    const q = item;
    const d = Number(appliedDistance);
    const p = Number(appliedPrice);

    // Turn the selected filters into the shape expected by the API helper
    const a = Object.keys(appliedFilters)
      .filter((key) => appliedFilters[key])
      .map((name) => ({ allergen_name: name }));

    if (!q.trim()) {
      setResults([]);
      setSelectedId(null);
      return;
    }

    setLoading(true);
    setError('');

    try {
      const response = await searchFood({
        item: q,
        distance: d,
        price: p,
        lat,
        lon,
        allergens: a,
      });

      const nextResults = response.results || [];
      if (requestId !== latestRequestRef.current) return;

      setResults(nextResults);

      // After a fresh search, always select the top result by default
      const topSortedResults = sortResultsList(nextResults, sortBy);
      setSelectedId(
        topSortedResults.length > 0 ? topSortedResults[0].menu_item_id : null
      );
    } catch (err) {
      if (requestId !== latestRequestRef.current) return;

      setError(err.message || 'Search failed.');
      setResults([]);
      setSelectedId(null);
    } finally {
      if (requestId === latestRequestRef.current) {
        setLoading(false);
      }
    }
  }

  function handleSubmit(e) {
    e.preventDefault();

    const trimmed = inputValue.trim();
    if (!trimmed) {
      handleClearSearch();
      return;
    }

    setItem(trimmed);
    setAppliedDistance(distance);
    setAppliedPrice(price);
    setAppliedFilters(filters);

    // Update the URL so this search can be refreshed/shared
    const params = new URLSearchParams();
    params.set('q', trimmed);
    params.set('distance', String(distance));
    params.set('price', String(price));

    setSearchParams(params);
  }

  function handleClearSearch() {
    setInputValue('');
    setItem('');
    setResults([]);
    setSelectedId(null);

    // Keep distance and price in the URL even when the text search is cleared
    const params = new URLSearchParams();
    params.set('distance', String(distance));
    params.set('price', String(price));
    Object.keys(filters)
      .filter((key) => filters[key])
      .forEach((filterName) => params.append('allergens', filterName));
    setSearchParams(params);
  }

  function applyButtonLogic() {
    setSidebarOpen(false);
    setAppliedDistance(distance);
    setAppliedPrice(price);
    setAppliedFilters(filters);

    const params = new URLSearchParams();
    if (item.trim()) {
      params.set('q', item.trim());
    }
    params.set('distance', String(distance));
    params.set('price', String(price));
    Object.keys(filters)
      .filter((key) => filters[key])
      .forEach((filterName) => params.append('allergens', filterName));

    setSearchParams(params);
  }

  const handleFilterChange = (e) => {
    const { name, checked } = e.target;
    setFilters((prev) => ({ ...prev, [name]: checked }));
  };

  useEffect(() => {
    sessionStorage.setItem('filters', JSON.stringify(filters));
  }, [filters]);

  useEffect(() => {
    sessionStorage.setItem('distance', String(distance));
  }, [distance]);

  useEffect(() => {
    sessionStorage.setItem('price', String(price));
  }, [price]);

  useEffect(() => {
    const stateToSave = {
      item,
      distance: appliedDistance,
      price: appliedPrice,
      filters: appliedFilters,
      results,
      selectedId,
      sortBy,
    };
    sessionStorage.setItem('resultsPageState', JSON.stringify(stateToSave));
  }, [item, appliedDistance, appliedPrice, appliedFilters, results, selectedId, sortBy]);

  const sortedResults = useMemo(() => {
    return sortResultsList(results, sortBy);
  }, [results, sortBy]);

  useEffect(() => {
    // When the sort changes, move selection to the new top result
    if (sortedResults.length > 0) {
      setSelectedId(sortedResults[0].menu_item_id);
    } else {
      setSelectedId(null);
    }
  }, [sortBy]); // eslint-disable-line react-hooks/exhaustive-deps

  const selectedResult =
    selectedId == null
      ? null
      : sortedResults.find((result) => result.menu_item_id === selectedId) ?? null;

  useEffect(() => {
    if (selectedId == null) return;
    const selectedCard = cardRefs.current[selectedId];

    // Scroll the chosen card into view inside the left results list
    if (selectedCard) {
      selectedCard.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    }
  }, [selectedId, sortedResults]);

  const locationStatus =
    userLat != null && userLon != null
      ? 'Using your location'
      : 'Location unavailable';

  return (
    <div className="resultsPage">
      <aside className={`sidebar ${sidebarOpen ? 'open' : ''}`}>
        <div className="sidebar-filter-header">
          <span className="sidebar-filter-title">Filters</span>
          <button onClick={() => setSidebarOpen(false)} className="filter-close-btn">
            ✕
          </button>
        </div>

        <div className="sidebar-filter-body">
          <div className="slider-group">
            <label>Within this distance: {distance} miles</label>
            <input
              type="range"
              min="1"
              max="50"
              value={distance}
              onChange={(e) => setDistance(Number(e.target.value))}
            />
            <label>Max price: ${price}</label>
            <input
              type="range"
              min="1"
              max="100"
              value={price}
              onChange={(e) => setPrice(Number(e.target.value))}
            />
          </div>

          <div className="filter-section">
            <p className="filter-section-title">Dietary Restrictions</p>
            <div className="filter-checkbox-grid">
              <label>
                <input
                  type="checkbox"
                  name="Pescatarian"
                  checked={filters.Pescatarian || false}
                  onChange={handleFilterChange}
                />
                Pescatarian
              </label>
              <label>
                <input
                  type="checkbox"
                  name="Vegetarian"
                  checked={filters.Vegetarian || false}
                  onChange={handleFilterChange}
                />
                Vegetarian
              </label>
              <label>
                <input
                  type="checkbox"
                  name="Vegan"
                  checked={filters.Vegan || false}
                  onChange={handleFilterChange}
                />
                Vegan
              </label>
              <label>
                <input
                  type="checkbox"
                  name="LactoseIntolerant"
                  checked={filters.LactoseIntolerant || false}
                  onChange={handleFilterChange}
                />
                Lactose Free
              </label>
              <label>
                <input
                  type="checkbox"
                  name="GlutenFree"
                  checked={filters.GlutenFree || false}
                  onChange={handleFilterChange}
                />
                Gluten Free
              </label>
            </div>
          </div>

          <div className="filter-section">
            <p className="filter-section-title">Allergens</p>
            <div className="filter-checkbox-grid">
              <label>
                <input
                  type="checkbox"
                  name="Peanut"
                  checked={filters.Peanut || false}
                  onChange={handleFilterChange}
                />
                Peanut
              </label>
              <label>
                <input
                  type="checkbox"
                  name="Tree Nut"
                  checked={filters['Tree Nut'] || false}
                  onChange={handleFilterChange}
                />
                Tree Nuts
              </label>
              <label>
                <input
                  type="checkbox"
                  name="Fish"
                  checked={filters.Fish || false}
                  onChange={handleFilterChange}
                />
                Fish
              </label>
              <label>
                <input
                  type="checkbox"
                  name="Shellfish"
                  checked={filters.Shellfish || false}
                  onChange={handleFilterChange}
                />
                Shellfish
              </label>
              <label>
                <input
                  type="checkbox"
                  name="Sesame"
                  checked={filters.Sesame || false}
                  onChange={handleFilterChange}
                />
                Sesame
              </label>
              <label>
                <input
                  type="checkbox"
                  name="Dairy"
                  checked={filters.Dairy || false}
                  onChange={handleFilterChange}
                />
                Dairy
              </label>
              <label>
                <input
                  type="checkbox"
                  name="Eggs"
                  checked={filters.Eggs || false}
                  onChange={handleFilterChange}
                />
                Eggs
              </label>
              <label>
                <input
                  type="checkbox"
                  name="Soy"
                  checked={filters.Soy || false}
                  onChange={handleFilterChange}
                />
                Soy
              </label>
              <label>
                <input
                  type="checkbox"
                  name="Gluten"
                  checked={filters.Gluten || false}
                  onChange={handleFilterChange}
                />
                Wheat/Gluten
              </label>
            </div>
          </div>
        </div>

        <div className="sidebar-filter-footer">
          <button onClick={applyButtonLogic} className="filter-apply-btn">
            Apply Filters
          </button>
        </div>
      </aside>

      <SettingsSidebar
        settingsOpen={settingsOpen}
        setSettingsOpen={setSettingsOpen}
        iconOption="Finder"
      />

      <button
        onClick={() => {
          setSidebarOpen(!sidebarOpen);
          setSettingsOpen(false);
        }}
        className="results-floating-button"
      >
        Filters
      </button>

      <button
        onClick={() => {
          setSettingsOpen(!settingsOpen);
          setSidebarOpen(false);
        }}
        className="filters-setting-button"
      >
        <Hamburger />
      </button>

      <div className="mobile-tab-bar">
        <button
          className={`mobile-tab ${mobileView === 'list' ? 'active' : ''}`}
          onClick={() => setMobileView('list')}
        >
          Results
        </button>
        <button
          className={`mobile-tab ${mobileView === 'map' ? 'active' : ''}`}
          onClick={() => setMobileView('map')}
        >
          Map
        </button>
      </div>

      <div className={`results-layout mobile-${mobileView}`}>
        <section className="results-panel">
          <div className="results-topbar">
            <form onSubmit={handleSubmit} className="results-search-form">
              <input
                className="results-search-input"
                type="text"
                value={inputValue}
                onChange={(e) => setInputValue(e.target.value)}
                placeholder="Ex. Cheapest burger near me"
              />

              {inputValue && (
                <button
                  type="button"
                  className="results-clear-button"
                  onClick={handleClearSearch}
                  aria-label="Clear search"
                >
                  ✕
                </button>
              )}

              <button type="submit" className="results-submit-button">
                <FaArrowCircleUp className="arrow-icon" />
              </button>
            </form>

            <div className="results-toolbar">
              <div className="results-toolbar-row">
                <span
                  className={`status-badge ${
                    userLat != null && userLon != null ? '' : 'pending'
                  }`}
                >
                  {locationStatus}
                </span>

                <button
                  className="toolbar-button"
                  onClick={() => {
                    sessionStorage.setItem('settingsPathOption', 'Find');
                    navigate('/home');
                  }}
                >
                  New Search
                </button>

                <div className="sort-select-wrap">
                  <select
                    className="sort-select"
                    value={sortBy}
                    onChange={(e) => setSortBy(e.target.value)}
                  >
                    <option value="relevance">Sort by Relevance</option>
                    <option value="distance">Sort by Distance</option>
                    <option value="price">Sort by Price</option>
                    <option value="name">Sort by Name</option>
                  </select>
                  <span className="sort-select-arrow">▼</span>
                </div>
              </div>
            </div>
          </div>

          <div className="results-summary">
            {loading && <p>Loading results...</p>}
            {!loading && error && <p className="error-text">{error}</p>}
            {!loading && !error && item.trim() && (
              <p>
                {sortedResults.length} result{sortedResults.length === 1 ? '' : 's'} for{' '}
                <span className="summary-query">"{item}"</span>
              </p>
            )}
            {!loading && !error && !item.trim() && (
              <p>Search for a menu item to see results.</p>
            )}
          </div>

          <div className="results-list">
            {sortedResults.map((result) => (
              <ResultCard
                key={result.menu_item_id}
                result={result}
                isSelected={selectedId === result.menu_item_id}
                isHovered={hoveredId === result.menu_item_id}
                onClick={() =>
                  setSelectedId((current) =>
                    current === result.menu_item_id ? null : result.menu_item_id
                  )
                }
                onHoverStart={() => setHoveredId(result.menu_item_id)}
                onHoverEnd={() => setHoveredId(null)}
                cardRef={(el) => {
                  if (el) cardRefs.current[result.menu_item_id] = el;
                }}
              />
            ))}

            {!loading && !error && item.trim() && sortedResults.length === 0 && (
              <div className="empty-state">
                <h3>No matching menu items were found.</h3>
                <p>Try changing your search, distance, price, or filters.</p>
              </div>
            )}
          </div>
        </section>

        <section className="map-panel">
          <MapView
            results={sortedResults}
            selectedId={selectedId}
            hoveredId={hoveredId}
            onSelect={setSelectedId}
            selectedResult={selectedResult}
            userCoords={coords}
          />
        </section>
      </div>
    </div>
  );
}

export default ResultsPage;
