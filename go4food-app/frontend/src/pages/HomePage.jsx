/* File contains the HomePage */
import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import '../App.css';
import Hamburger from '../components/Hamburger';
import SettingsSidebar from '../components/SettingsSidebar';
import { FaArrowCircleUp } from "react-icons/fa";

function HomePage() {
  const [item, setItem] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  const navigate = useNavigate();

  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [distance, setDistance] = useState(10);
  const [price, setPrice] = useState(30);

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

      navigate(`/results?${params.toString()}`);
    } catch (err) {
      setError(err.message || 'Failed to navigate to results');
      console.error("Error submitting food item:", err);
    } finally {
      setLoading(false);
    }
  }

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
      </aside>

      {/* Settings Sidebar (Left sidebar) */}
      <SettingsSidebar
        settingsOpen={settingsOpen}
        setSettingsOpen={setSettingsOpen}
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