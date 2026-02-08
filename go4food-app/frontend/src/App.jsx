import { useState } from 'react'
import reactLogo from './assets/react.svg'
import viteLogo from '/vite.svg'
import './App.css'
import { submitFoodItem } from './api/client';


function App() {
  const [item, setItem] = useState("");
  const [mytxt, setMytxt] = useState("");
  const [backendResponse, setBackendResponse] = useState("");
  const[loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  const [sidebarOpen, setSidebarOpen] = useState(false);

  function handleChange(e) {
    setItem(e.target.value);

    if(e.target.value === "") {
      setBackendResponse("");
      setError(null);
      setMytxt("");
    }
  }

  async function handleSubmit(e) {
    e.preventDefault();
    setMytxt(item);
    setLoading(true);
    setError(null);

    try {
      const response = await submitFoodItem(item);
      setBackendResponse(response.message);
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
      <aside className={`sidebar ${sidebarOpen ? "open" : ""}`}>
        <h3>Sidebar</h3>
        <p>Future options here</p>
      </aside>

      {/* Main content */}
      <main className={`main ${sidebarOpen ? "shifted" : ""}`}>
  
          <button onClick={() => setSidebarOpen(!sidebarOpen)} 
            className={sidebarOpen ? "filters-back" : "filters-button"}>
          {sidebarOpen ? "<- Filters" : "Filters"}
        </button>


        <form onSubmit={handleSubmit}>
          <label>
            <input
              className="bar"
              type="text"
              value={item}
              onChange={handleChange}
            />
          </label>
          <input type="submit" />
        </form>
      {/* 
        {loading && <p>Loading...</p>}
        {error && <p style={{ color: "red" }}>{error}</p>}
      */}
        {mytxt && <p>Food You Typed: {mytxt}</p>}
        {backendResponse && <p>Backend Response: {backendResponse}</p>}
      </main>
    </div>
  );
}

export default App;