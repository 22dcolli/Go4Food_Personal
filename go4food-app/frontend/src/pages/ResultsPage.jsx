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

  // inputValue is what the user is typing right now
  // item is the actual search we have officially submitted
  // Keeping them separate stops the page from searching on every single key press
  const [inputValue, setInputValue] = useState(initialQuery);
  const [item, setItem] = useState(initialQuery);
  const [distance, setDistance] = useState(initialDistance);
  const [price, setPrice] = useState(initialPrice);

  const [filters, setFilters] = useState(() => {
    try {
      const stored = sessionStorage.getItem('filters');
      return stored ? JSON.parse(stored) : persistedResultsState?.filters || {};
    } catch {
      return persistedResultsState?.filters || {};
    }
  });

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
    if (coords?.lat != null && coords?.lon != null) return;

    if (!navigator.geolocation) return;

    navigator.geolocation.getCurrentPosition(
      (position) => {
        const nextCoords = {
          lat: position.coords.latitude,
          lon: position.coords.longitude,
        };
        setCoords(nextCoords);
        sessionStorage.setItem('userCoords', JSON.stringify(nextCoords));
      },
      () => {
        // Leave coords empty if location fails or is denied
        setCoords({ lat: null, lon: null });
      }
    );
  }, [coords]);

  useEffect(() => {
    if (!item.trim()) {
      setResults([]);
      setSelectedId(null);
      return;
    }

    // Search only when the real submitted search/filter state changes, don't update on every change
    fetchResults(coords?.lat ?? null, coords?.lon ?? null);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [item, distance, price, filters, coords]);

  async function fetchResults(lat, lon) {
    const q = item;
    const d = Number(distance);
    const p = Number(price);

    // Turn the selected filters into the shape expected by the API helper
    const a = Object.keys(filters)
      .filter((key) => filters[key])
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
      setResults(nextResults);

      // After a fresh search, always select the top result by default
      const topSortedResults = sortResultsList(nextResults, sortBy);
      setSelectedId(
        topSortedResults.length > 0 ? topSortedResults[0].menu_item_id : null
      );
    } catch (err) {
      setError(err.message || 'Search failed.');
      setResults([]);
      setSelectedId(null);
    } finally {
      setLoading(false);
    }
  }

  function handleSubmit(e) {
    e.preventDefault();

    const trimmed = inputValue.trim();
    setItem(trimmed);

    // Update the URL so this search can be refreshed/shared
    const params = new URLSearchParams({
      q: trimmed,
      distance: String(distance),
      price: String(price),
    });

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
    setSearchParams(params);
  }

  function applyButtonLogic() {
    setSidebarOpen(false);

    const params = new URLSearchParams({
      q: item.trim(),
      distance: String(distance),
      price: String(price),
    });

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
      distance,
      price,
      filters,
      results,
      selectedId,
      sortBy,
    };
    sessionStorage.setItem('resultsPageState', JSON.stringify(stateToSave));
  }, [item, distance, price, filters, results, selectedId, sortBy]);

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

  const activeFilters = Object.keys(filters).filter((key) => filters[key]);

  const removeFilter = (filterName) => {
    setFilters((prev) => ({ ...prev, [filterName]: false }));
  };

  const clearAllFilters = () => {
    const cleared = {};
    Object.keys(filters).forEach((key) => {
      cleared[key] = false;
    });
    setFilters(cleared);
  };

  const locationStatus =
    coords?.lat != null && coords?.lon != null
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
                placeholder="Cheapest milkshake near me"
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
                    coords?.lat != null && coords?.lon != null ? '' : 'pending'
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

              {activeFilters.length > 0 && (
                <div className="filter-chip-row">
                  {activeFilters.map((filterName) => (
                    <button
                      key={filterName}
                      type="button"
                      className="active-filter-chip"
                      onClick={() => removeFilter(filterName)}
                    >
                      {filterName}
                      <span className="chip-remove-button">✕</span>
                    </button>
                  ))}

                  <button
                    type="button"
                    className="clear-filters-chip"
                    onClick={clearAllFilters}
                  >
                    Clear filters
                  </button>
                </div>
              )}
            </div>
          </div>

          <div className="results-summary">
            {loading && <p>Loading results...</p>}
            {!loading && error && <p className="error-text">{error}</p>}
            {!loading && !error && (
              <p>
                {sortedResults.length} result{sortedResults.length === 1 ? '' : 's'} for{' '}
                <span className="summary-query">"{item}"</span>
              </p>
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

            {!loading && !error && sortedResults.length === 0 && (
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