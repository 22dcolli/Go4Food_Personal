/* File contains the HomePage */
import { useState, useEffect } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import '../App.css';
import Hamburger from '../components/Hamburger';
import SettingsSidebar from '../components/SettingsSidebar';
import { FaArrowCircleUp, FaUser } from "react-icons/fa";

function HomePage() {
  const [item, setItem] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  const navigate = useNavigate();

  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [distance, setDistance] = useState(() => {
    const savedDistance = sessionStorage.getItem("distance");
    return savedDistance !== null ? Number(savedDistance) : 10;
  });
  const [price, setPrice] = useState(() => {
    const savedPrice = sessionStorage.getItem("price");
    return savedPrice !== null ? Number(savedPrice) : 30;
  });
  const [filters, setFilters] = useState(() => {
    try {
      const saved = sessionStorage.getItem("filters");
      return saved ? JSON.parse(saved) : {};
    } catch {
      return {};
    }
  });
  const [settingsPathOption, setSettingsPathOption] = useState(() =>
    sessionStorage.setItem("settingsPathOption", "Find")
  );

  const selectedItems = Object.keys(filters).filter(
        (key) => filters[key]
    );

  function handleChange(e) {
    setItem(e.target.value);

    if (e.target.value === "") {
      setError(null);
    }
  }

  async function applyButtonLogic() {
    setSidebarOpen(false);
  }

  async function handleSubmit(e) {
    e.preventDefault();

    if (!item.trim()) return;

    setLoading(true);
    setError(null);

    try {
      // Save the current filter state before navigating away.
      sessionStorage.setItem("distance", String(distance));
      sessionStorage.setItem("price", String(price));
      sessionStorage.setItem("filters", JSON.stringify(filters));

      // Instead of searching on the home page, we pass the search info to the results page.
      const params = new URLSearchParams({
        q: item.trim(),
        distance: String(distance),
        price: String(price),
      });
      // Add each selected filter (allergens/dietary restrictions) to the URL parameters
      selectedItems.forEach((allergen) => params.append('allergens', allergen));

      setSettingsPathOption("Results");
      sessionStorage.setItem("settingsPathOption", "Results");
      navigate(`/results?${params.toString()}`);
    } catch (err) {
      setError(err.message || 'Failed to navigate to results');
      console.error("Error submitting food item:", err);
    } finally {
      setLoading(false);
    }
  }

  const handleFilterChange = (e) => {
        const { name, checked } = e.target;
        setFilters((prev) => ({ ...prev, [name]: checked }));
    };

  useEffect(() => {
    sessionStorage.setItem("distance", String(distance));
  }, [distance]);

  useEffect(() => {
    sessionStorage.setItem("price", String(price));
  }, [price]);

  useEffect(() => {
    sessionStorage.setItem("filters", JSON.stringify(filters));
  }, [filters]);

  return (
    <div className="homePage">
      <aside className={`sidebar ${sidebarOpen ? "open" : ""}`}>
        <div className="sidebar-filter-header">
          <button onClick={() => setSidebarOpen(false)} className="filter-close-btn">✕</button>
          <span className="sidebar-filter-title">Filters</span>
        </div>

        <div className="sidebar-filter-body">
          <div className="slider-group">
            <label>Within this distance: {distance} miles</label>
            <input type="range" min="0" max="50" value={distance}
              onChange={(e) => setDistance(Number(e.target.value))} />
            <label>Max price: ${price}</label>
            <input type="range" min="0" max="100" value={price}
              onChange={(e) => setPrice(Number(e.target.value))} />
          </div>

          <div className="filter-section">
            <p className="filter-section-title">Dietary Restrictions</p>
            <div className="filter-checkbox-grid">
              <label><input type="checkbox" name="Pescatarian" checked={filters.Pescatarian || false} onChange={handleFilterChange} />Pescatarian</label>
              <label><input type="checkbox" name="Vegetarian" checked={filters.Vegetarian || false} onChange={handleFilterChange} />Vegetarian</label>
              <label><input type="checkbox" name="Vegan" checked={filters.Vegan || false} onChange={handleFilterChange} />Vegan</label>
              <label><input type="checkbox" name="LactoseIntolerant" checked={filters.LactoseIntolerant || false} onChange={handleFilterChange} />Lactose Free</label>
              <label><input type="checkbox" name="GlutenFree" checked={filters.GlutenFree || false} onChange={handleFilterChange} />Gluten Free</label>
            </div>
          </div>

          <div className="filter-section">
            <p className="filter-section-title">Allergens</p>
            <div className="filter-checkbox-grid">
              <label><input type="checkbox" name="Peanut" checked={filters.Peanut || false} onChange={handleFilterChange} />Peanut</label>
              <label><input type="checkbox" name="Tree Nut" checked={filters["Tree Nut"] || false} onChange={handleFilterChange} />Tree Nuts</label>
              <label><input type="checkbox" name="Fish" checked={filters.Fish || false} onChange={handleFilterChange} />Fish</label>
              <label><input type="checkbox" name="Shellfish" checked={filters.Shellfish || false} onChange={handleFilterChange} />Shellfish</label>
              <label><input type="checkbox" name="Sesame" checked={filters.Sesame || false} onChange={handleFilterChange} />Sesame</label>
              <label><input type="checkbox" name="Dairy" checked={filters.Dairy || false} onChange={handleFilterChange} />Dairy</label>
              <label><input type="checkbox" name="Eggs" checked={filters.Eggs || false} onChange={handleFilterChange} />Eggs</label>
              <label><input type="checkbox" name="Soy" checked={filters.Soy || false} onChange={handleFilterChange} />Soy</label>
              <label><input type="checkbox" name="Gluten" checked={filters.Gluten || false} onChange={handleFilterChange} />Wheat/Gluten</label>
            </div>
          </div>

          <p className="filter-signin-note">
            Save preferences by signing in: <Link to="/profile"><FaUser /> Profile</Link>
          </p>
        </div>

        <div className="sidebar-filter-footer">
          <button onClick={() => applyButtonLogic()} className="filter-apply-btn">Apply Filters</button>
        </div>
      </aside>

      <SettingsSidebar
        settingsOpen={settingsOpen}
        setSettingsOpen={setSettingsOpen}
        iconOption="Finder"
      />

      <button
        onClick={() => { setSidebarOpen(!sidebarOpen); setSettingsOpen(false); }}
        className="filters-button"
      >
        Filters
      </button>

      <button
        onClick={() => { setSettingsOpen(!settingsOpen); setSidebarOpen(false); }}
        className="settings-button"
      >
        <Hamburger />
      </button>

      <div className="home-overlay" />

      <main className={`main ${sidebarOpen ? "left-shifted" : ""} ${settingsOpen ? "right-shifted" : ""}`}>
        <div className="home-center">
          <h1 className="home-title">Go4Food</h1>
          <p className="home-tagline">Search any menu item and find the best price near you</p>

          <form className="search-form" onSubmit={handleSubmit}>
            <input
              className="bar"
              type="text"
              value={item}
              onChange={handleChange}
              placeholder="Ex. Cheapest milkshake near me..."
            />
            <button type="submit" className="submit-button" disabled={loading}>
              <FaArrowCircleUp className="arrow-icon" />
            </button>
          </form>

          <div className="home-suggestions">
            <span className="home-suggestions-label">Try:</span>
            {["Cheapest burger", "Chicken near me", "Vegetarian pasta"].map((s) => (
              <button key={s} className="home-suggestion-chip" onClick={() => setItem(s)}>{s}</button>
            ))}
          </div>

          {error && <p className="error-text home-error">{error}</p>}

        </div>
      </main>
    </div>
  );
}

export default HomePage;