/* File contains the HomePage */
import { useState, useEffect } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import '../App.css';
import Hamburger from '../components/Hamburger';
import SettingsSidebar from '../components/SettingsSidebar';
import { FaArrowCircleUp } from "react-icons/fa";
import { FaUser } from 'react-icons/fa';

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
      {/* Sidebar */}
      <aside className={`sidebar ${sidebarOpen ? "open" : ""}`}>
        <button onClick={() => setSidebarOpen(false)} className="close-button">
          Back
        </button>
        <button onClick={() => applyButtonLogic()} className="apply-button">
          Apply Filters
        </button>

        <div className="slider-group">
          <label>
            Within This Distance: {distance} miles
          </label>
          <input
            type="range"
            min="0"
            max="50"
            value={distance}
            onChange={(e) => setDistance(Number(e.target.value))}
          />
          <label>
            Max Price: ${price}
          </label>
          <input
            type="range"
            min="0"
            max="100"
            value={price}
            onChange={(e) => setPrice(Number(e.target.value))}
          />
        </div>
        {/* its the filter.item || false so that it remains
           true or false and doesn't become undefined */}
        <div className="checkbox-row">
          <div className="checkbox-column">
            <h3 className="title">Dietary Restrictions: </h3>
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
            <h3 className="title">Allergens: </h3>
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
                    name="Seasame"
                    checked={filters.Seasame || false}
                    onChange={handleFilterChange}
                />
                Seasame
            </label>

            <label>
                <input
                    type="checkbox"
                    name="Milk"
                    checked={filters.Milk || false}
                    onChange={handleFilterChange}
                />
                Milk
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
                    name="Soybeans"
                    checked={filters.Soybeans || false}
                    onChange={handleFilterChange}
                />
                Soybeans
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
        <p>If you would like to save your dietary restrictions and allergen preferences,
          please sign in here: <Link to="/profile"><FaUser /></Link> 
        </p>
        {/* Used to display selection, will remove later */}
        {selectedItems.length > 0 && (
            <p>Selected: {selectedItems.join(", ")}</p>
        )}
      </aside>

      {/* Settings Sidebar (Left sidebar) */}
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
        className="filters-button"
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

      {/* Main content */}
      <main className={`main ${sidebarOpen ? "left-shifted" : ""} ${settingsOpen ? "right-shifted" : ""}`}>
        <div className="search-container">
          <form className="search-form" onSubmit={handleSubmit}>
            <label>
              <input
                className="bar"
                type="text"
                value={item}
                onChange={handleChange}
                placeholder="Ex. Cheapest Milkshake Near Me..."
              />
            </label>
            <button type="submit" className="submit-button" disabled={loading}>
              <FaArrowCircleUp className="arrow-icon" />
            </button>
          </form>
        </div>

        {/* Keep lightweight error handling on the page */}
        {error && <p className="error-text">{error}</p>}
      
      </main>
    </div>
  );
}

export default HomePage;