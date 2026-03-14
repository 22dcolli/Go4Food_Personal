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

  const initialQuery = searchParams.get('q') || '';
  const initialDistance = Number(searchParams.get('distance') || 10);
  const initialPrice = Number(searchParams.get('price') || 30);

  const [item, setItem] = useState(initialQuery);
  const [distance, setDistance] = useState(initialDistance);
  const [price, setPrice] = useState(initialPrice);
  const [results, setResults] = useState([]);
  const [selectedId, setSelectedId] = useState(null);
  const [sortBy, setSortBy] = useState('relevance');
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [coords, setCoords] = useState({ lat: null, lon: null });

  const queryValue = searchParams.get('q') || '';
  const distanceValue = searchParams.get('distance') || '10';
  const priceValue = searchParams.get('price') || '30';

  useEffect(() => {
    if (!navigator.geolocation) {
      fetchResults(null, null);
      return;
    }

    navigator.geolocation.getCurrentPosition(
      (position) => {
        const lat = position.coords.latitude;
        const lon = position.coords.longitude;
        setCoords({ lat, lon });
        fetchResults(lat, lon);
      },
      () => {
        fetchResults(null, null);
      }
    );
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [queryValue, distanceValue, priceValue]);

  async function fetchResults(lat, lon) {
    const q = queryValue;
    const d = Number(distanceValue);
    const p = Number(priceValue);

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
      });

      setResults(response.results || []);
      if ((response.results || []).length > 0) {
        setSelectedId(response.results[0].menu_item_id);
      } else {
        setSelectedId(null);
      }
    } catch (err) {
      setError(err.message);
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
      </aside>

      <SettingsSidebar
        settingsOpen={settingsOpen}
        setSettingsOpen={setSettingsOpen}
        iconOption="Profile"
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
              <button className="toolbar-button" onClick={() => navigate('/home')}>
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