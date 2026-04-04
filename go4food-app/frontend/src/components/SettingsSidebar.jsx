/* Old import: import { FaUser } from 'react-icons/fa'; */
import { FaUserCircle } from "react-icons/fa";
import { FaHeart } from 'react-icons/fa';
import { FaTriangleExclamation } from 'react-icons/fa6';
import { FaEnvelope } from 'react-icons/fa';
import { FaMagnifyingGlass } from "react-icons/fa6";
import { FaArrowRightLong } from "react-icons/fa6";
import { Link } from 'react-router-dom';
import './SettingsSidebar.css';

function SettingsSidebar({settingsOpen, setSettingsOpen, finderOption, iconOption}) {
  return (
    <aside className={`settingsBar ${settingsOpen ? "open" : ""}`}>
      <div className="sidebar-header">
        <p className="sidebar-app-name">Go4Food</p>
        <button onClick={() => setSettingsOpen(false)} className="settings-close-button">
          <FaArrowRightLong className="close-icon" />
        </button>
      </div>

      <nav className="settings-links">
        {finderOption === "Results"
          ? <Link to="/results" className={`links ${iconOption === "Finder" ? "finder" : ""}`}><FaMagnifyingGlass className="icons" /> Food Finder</Link>
          : <Link to="/home" className={`links ${iconOption === "Finder" ? "finder" : ""}`}><FaMagnifyingGlass className="icons" /> Food Finder</Link>}
        <Link to="/profile" className={`links ${iconOption === "Profile" ? "profile" : ""}`}><FaUserCircle className="icons" /> Profile</Link>
        <Link to="/favorites" className={`links ${iconOption === "Favorites" ? "favorites" : ""}`}><FaHeart className="icons" /> Favorites</Link>
        <Link to="/disclaimer" className={`links ${iconOption === "Disclaimer" ? "disclaimer" : ""}`}><FaTriangleExclamation className="icons" /> Disclaimer</Link>
        <Link to="/contact" className={`links ${iconOption === "Contact" ? "contact" : ""}`}><FaEnvelope className="icons" /> Contact Us</Link>
      </nav>
    </aside>
  );
}

export default SettingsSidebar;