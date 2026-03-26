import { useEffect, useMemo, useState } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import '../App.css';
import { searchFood } from '../api/client';
import Hamburger from '../components/Hamburger';
import SettingsSidebar from '../components/SettingsSidebar';
import ResultCard from '../components/ResultCard';
import MapView from '../components/MapView';
import { FaArrowCircleUp } from "react-icons/fa";

function ResultsPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const navigate = useNavigate();

  const persistedResultsState = (() => {
    try {
      const saved = sessionStorage.getItem('resultsPageState');
      return saved ? JSON.parse(saved) : null;
    } catch {
      return null;
    }
  })();

  const initialQuery =
    searchParams.get('q') || persistedResultsState?.item || '';
  const initialDistance = Number(
    searchParams.get('distance') ?? persistedResultsState?.distance ?? 10
  );
  const initialPrice = Number(
    searchParams.get('price') ?? persistedResultsState?.price ?? 30
  );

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
  const [sortBy, setSortBy] = useState(
    persistedResultsState?.sortBy || 'relevance'
  );
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [coords, setCoords] = useState({ lat: null, lon: null });

  const queryValue = item;
  const distanceValue = String(distance);
  const priceValue = String(price);

  useEffect(() => {
    const saved = sessionStorage.getItem('resultsPageState');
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
        // ignore parse errors
      }
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    if (!item.trim()) {
      setResults([]);
      setSelectedId(null);
      return;
    }

    const fetchCurrent = async () => {
      if (!navigator.geolocation) {
        await fetchResults(null, null);
        return;
      }
      navigator.geolocation.getCurrentPosition(
        async (position) => {
          const lat = position.coords.latitude;
          const lon = position.coords.longitude;
          setCoords({ lat, lon });
          await fetchResults(lat, lon);
        },
        async () => {
          await fetchResults(null, null);
        }
      );
    };

    fetchCurrent();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [item, distance, price, filters]);

  async function fetchResults(lat, lon) {
    const q = item;
    const d = Number(distance);
    const p = Number(price);
    // Take the filters, find the allergens/dietary restrictions that were clicked, and then format it to the way the backend expects
    // by using map to map each allergen with the format of the expected object
    const a = Object.keys(filters).filter((key) => filters[key]).map(name => ({ allergen_name: name }));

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
        allergens: a
      });

      setResults(response.results || []);
      if ((response.results || []).length > 0) {
        setSelectedId(response.results[0].menu_item_id);
      } else {
        setSelectedId(null);
      }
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

    const params = new URLSearchParams({
      q: item.trim(),
      distance: String(distance),
      price: String(price),
    });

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
    sessionStorage.setItem("filters", JSON.stringify(filters));
  }, [filters]);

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
    const copy = [...results];

    if (sortBy === 'distance') {
      copy.sort((a, b) => {
        const aVal = a.distance_miles ?? Number.MAX_SAFE_INTEGER;
        const bVal = b.distance_miles ?? Number.MAX_SAFE_INTEGER;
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
      // Relevance uses the match score returned by the backend search query.
      copy.sort((a, b) => b.match_score - a.match_score);
    }

    return copy;
  }, [results, sortBy]);

  const selectedResult =
    sortedResults.find((result) => result.menu_item_id === selectedId) ||
    sortedResults[0] ||
    null;

  return (
    <div className="resultsPage">
      <aside className={`sidebar ${sidebarOpen ? "open" : ""}`}>
        <button onClick={() => setSidebarOpen(false)} className="close-button">
          Back
        </button>
        <button onClick={applyButtonLogic} className="apply-button">
          Apply Filters
        </button>

        <div className="slider-group">
          <label>Within This Distance: {distance} miles</label>
          <input
            type="range"
            min="1"
            max="50"
            value={distance}
            onChange={(e) => setDistance(Number(e.target.value))}
          />

          <label>Max Price: ${price}</label>
          <input
            type="range"
            min="1"
            max="100"
            value={price}
            onChange={(e) => setPrice(Number(e.target.value))}
          />
        </div>

        <div className="checkbox-row">
          <div className="checkbox-column">
            <h3 className="title">Dietary Restrictions:</h3>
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
              Lactose Intolerant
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
          <div className="checkbox-column">
            <h3 className="title">Allergens:</h3>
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
                name="TreeNut"
                checked={filters.TreeNut || false}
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
                name="Soybeans"
                checked={filters.Soybeans || false}
                onChange={handleFilterChange}
              />
              Soybeans
            </label>
            <label>
              <input
                type="checkbox"
                name="Seasame"
                checked={filters.Seasame || false}
                onChange={handleFilterChange}
              />
              Seasame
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
                name="Wheat"
                checked={filters.Wheat || false}
                onChange={handleFilterChange}
              />
              Wheat
            </label>
          </div>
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
        className="filters-button results-floating-button"
      >
        Filters
      </button>

      <button
        onClick={() => {
          setSettingsOpen(!settingsOpen);
          setSidebarOpen(false);
        }}
        className="settings-button"
      >
        <Hamburger />
      </button>

      <div className="results-layout">
        <section className="results-panel">
          <div className="results-topbar">
            <form onSubmit={handleSubmit} className="results-search-form">
              <input
                className="results-search-input"
                type="text"
                value={item}
                onChange={(e) => setItem(e.target.value)}
                placeholder="Cheapest milkshake near me"
              />
              <button type="submit" className="results-submit-button">
                <FaArrowCircleUp className="arrow-icon" />
              </button>
            </form>

            <div className="results-toolbar">
              <button className="toolbar-button" onClick={() => { sessionStorage.setItem("settingsPathOption", "Find"); navigate('/home') }}>
                New Search
              </button>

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
            </div>
          </div>

          <div className="results-summary">
            {loading && <p>Loading results...</p>}
            {!loading && error && <p className="error-text">{error}</p>}
            {!loading && !error && (
              <p>
                {sortedResults.length} result{sortedResults.length === 1 ? '' : 's'} for "{searchParams.get('q') || ''}"
              </p>
            )}
          </div>

          <div className="results-list">
            {sortedResults.map((result) => (
              <ResultCard
                key={result.menu_item_id}
                result={result}
                isSelected={selectedId === result.menu_item_id}
                onClick={() => setSelectedId(result.menu_item_id)}
              />
            ))}

            {!loading && !error && sortedResults.length === 0 && (
              <div className="empty-state">
                No matching menu items were found.
              </div>
            )}
          </div>
        </section>

        <section className="map-panel">
          <MapView
            results={sortedResults}
            selectedId={selectedId}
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