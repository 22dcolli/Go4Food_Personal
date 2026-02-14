import { useState } from 'react'
import './App.css'
import { submitFilters, submitFoodItem } from './api/client';
import Hamburger from './Hamburger';
import { FaUser } from 'react-icons/fa';


function App() {
  const [item, setItem] = useState("");
  const [mytxt, setMytxt] = useState("");
  const [backendResponseFoodItem, setBackendResponseFoodItem] = useState("");
  const[backendResponseFilters, setBackendResponseFilters] = useState("");
  const[loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [distance, setDistance] = useState(0);
  const [price, setPrice] = useState(0);

  function handleChange(e) {
    setItem(e.target.value);

    if(e.target.value === "") {
      setBackendResponseFoodItem("");
      setBackendResponseFilters("");
      setError(null);
      setMytxt("");
    }
  }

  async function applyButtonLogic(){
    setSidebarOpen(false);
    alert(`distance = ${distance} miles, price = $${price}`);

    try {
      const response = await submitFilters(distance, price);
      setBackendResponseFilters(response.message);
      console.log("Backend response:", response);
    } catch (err) {
      setError(err.message);
      console.error("Error submitting filters:", err);
    } finally {
      setLoading(false);
    }
  }

  async function handleSubmit(e) {
    e.preventDefault();
    setMytxt(item);
    setLoading(true);
    setError(null);

    try {
      const response = await submitFoodItem(item);
      setBackendResponseFoodItem(response.message);
      console.log("Backend response:", response);
    } catch (err) {
      setError(err.message);
      console.error("Error submitting food item:", err);
    } finally {
      setLoading(false);
    }
  }
  return (
    <div className="app">
      {/* Sidebar */}
      <div style={{display: 'flex', alignItems: 'center'}}>
        <FaUser size={24} style={{ marginRight: '0.5rem' }} />
        <span>Profile</span>
      </div>
      <aside className={`sidebar ${sidebarOpen ? "open" : ""}`}>
        <button onClick={() => setSidebarOpen(false)} className="close-button">
          Back
        </button>
        <button onClick={()=> applyButtonLogic()} className="apply-button">
          Apply Filters
        </button>
        <div className="slider-group">
          <label>
            Within This Distance: {distance} miles
          </label>
          <input
            type="range"
            min="0"
            max="100"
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

      <aside className={`settingsBar ${settingsOpen ? "open" : ""}`}>
        <button onClick={()=> setSettingsOpen(false)} 
        className = "settings-close-button">
          Back
        </button>
        <p style = {{padding: "1rem"}}>Settings</p>
      </aside>
      <button onClick={() => {setSidebarOpen(!sidebarOpen); 
                setSettingsOpen(false);}} 
                className="filters-button">
          Filters
        </button>
        <button onClick={() => {setSettingsOpen(!settingsOpen);
                setSidebarOpen(false);}}
                className="settings-button">
          <Hamburger />
        </button>

      {/* Main content */}
      <main className={`main ${sidebarOpen ? "left-shifted" : ""} 
            ${settingsOpen ? "right-shifted" : ""}`}>
        <form onSubmit={handleSubmit}>
          <label>
            <input
              className="bar"
              type="text"
              value={item}
              onChange={handleChange}
            />
          </label>
          <input type="submit" /> {/* We can use value to change the title */}
        </form>
        {mytxt && <p>Food You Typed: {mytxt}</p>}
        {}
        {backendResponseFoodItem && <p>Backend Response: {backendResponseFoodItem}</p>}
        {backendResponseFilters && <p>Backend Response: {backendResponseFilters}</p>}
      </main>
    </div>
  );
}

export default App;