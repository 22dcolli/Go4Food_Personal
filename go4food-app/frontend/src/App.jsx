import { useState } from 'react'
import reactLogo from './assets/react.svg'
import viteLogo from '/vite.svg'
import './App.css'


function App() {
  const [item, setItem] = useState("");
  const [mytxt, setMytxt] = useState("");
  function handleChange(e) {
    setItem(e.target.value);

    if(e.target.value === "") {
      setMytxt("");
    }
  }

  function handleSubmit(e) {
    e.preventDefault();
    setMytxt(item);
  }
  return (
    <>
    <form onSubmit={handleSubmit}>
      <label>
        <input className = "bar"
          type="text" 
          value={item}
          onChange={handleChange}
        />
      </label>
      <input type="submit" />
    </form>
    {mytxt && (<p>Food You Typed: {mytxt}</p>)}
    </>
  )
}

export default App

/*
function AppPrevious() {
  const [count, setCount] = useState(0)

  return (
    <>
      <div>
        <a href="https://vite.dev" target="_blank">
          <img src={viteLogo} className="logo" alt="Vite logo" />
        </a>
        <a href="https://react.dev" target="_blank">
          <img src={reactLogo} className="logo react" alt="React logo" />
        </a>
      </div>
      <h1>Vite + React</h1>
      <div className="card">
        <button onClick={() => setCount((count) => count + 1)}>
          count is {count}
        </button>
        <p>
          Edit <code>src/App.jsx</code> and save to test HMR
        </p>
      </div>
      <p className="read-the-docs">
        Click on the Vite and React logos to learn more
      </p>
      Added this code to see if changes were happening live
      Feel free to mess with the words to see if changes
       live for you as well to make sure its working correctly. 
      <p>Welcome to Go4Food App! Testing changes!</p>
    </>
  )
}
*/
