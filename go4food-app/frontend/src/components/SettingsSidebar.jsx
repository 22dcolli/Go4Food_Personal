import { FaUser } from 'react-icons/fa';
import { FaHeart } from 'react-icons/fa';
import { FaTriangleExclamation } from 'react-icons/fa6';
import { FaEnvelope } from 'react-icons/fa';
import { FaMagnifyingGlass } from "react-icons/fa6";
import { Link } from 'react-router-dom';
import './SettingsSidebar.css';

function SettingsSidebar({settingsOpen, setSettingsOpen, iconOption}) {
  return (
    <aside className={`settingsBar ${settingsOpen ? "open" : ""}`}>
      <button onClick={()=> setSettingsOpen(false)} 
      className = "settings-close-button">
        Back
      </button>
      <p style = {{padding: "1rem"}}>Settings</p>
      <div className="settings-links">
        {/*Using conditional to change which button is listed. Switches between profile and finder */}
        {iconOption === "Finder" ? <Link to="/home" className="no-hyperlink"><FaMagnifyingGlass /> Food Finder</Link> 
        : iconOption === "Results" ? <Link to="/results" className="no-hyperlink"><FaMagnifyingGlass /> Food Finder</Link> 
        : <Link to="/profile" className="no-hyperlink"><FaUser /> Profile</Link> }

        {iconOption === "Finder3" ? <Link to="/home" className="no-hyperlink"><FaMagnifyingGlass /> Food Finder</Link>
        : iconOption === "Results3" ? <Link to="/results" className="no-hyperlink"><FaMagnifyingGlass /> Food Finder</Link>
        : <Link to="/favorites" className="no-hyperlink"><FaHeart /> Favorites</Link> }

        {iconOption === "Finder1" ? <Link to="/home" className="no-hyperlink"><FaMagnifyingGlass /> Food Finder</Link>
        : iconOption === "Results1" ? <Link to="/results" className="no-hyperlink"><FaMagnifyingGlass /> Food Finder</Link>
        : <Link to="/disclaimer" className="no-hyperlink"><FaTriangleExclamation /> Disclaimer</Link> }
        
        {iconOption === "Finder2" ? <Link to="/home" className="no-hyperlink"><FaMagnifyingGlass /> Food Finder</Link> 
        : iconOption === "Results2" ? <Link to="/results" className="no-hyperlink"><FaMagnifyingGlass /> Food Finder</Link>
        : <Link to="/contact" className="no-hyperlink"><FaEnvelope /> Contact Us</Link> }
        {/* Old code example <Link to="/profile" className="no-hyperlink"><FaUser /> Profile</Link>*/}
      </div>
    </aside>
  );
}

export default SettingsSidebar;