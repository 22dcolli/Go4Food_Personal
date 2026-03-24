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
      <button onClick={()=> setSettingsOpen(false)} 
      className = "settings-close-button">
        <FaArrowRightLong className="close-icon"/>
      </button>
      <p className="settings-title">Settings</p>
      <div className="link-container">
        <div className="settings-links">
          {/* Old code logic and comment: Using conditional to change which button is listed. Also switches between whoch food finder page.
          Say you move from the home page to another page, the food finder needs to bring you back to the home page 
          where as if you were in the results page and go somewhere else, food finder brings you back to the 
          results page. This is done with session storage to rememeber what food finder page we were on and then
          each respective page accesses the value and then uses it to decide what iconOption to pass.
          {iconOption === "Finder" ? <Link to="/home" className="links"><FaMagnifyingGlass className="icons"/> Food Finder</Link> 
          : iconOption === "Results" ? <Link to="/results" className="links"><FaMagnifyingGlass className="icons"/> Food Finder</Link> 
          : <Link to="/profile" className="links"><FaUserCircle className="icons"/> Profile</Link> }

          {iconOption === "Finder3" ? <Link to="/home" className="links"><FaMagnifyingGlass className="icons"/> Food Finder</Link>
          : iconOption === "Results3" ? <Link to="/results" className="links"><FaMagnifyingGlass className="icons"/> Food Finder</Link>
          : <Link to="/favorites" className="links"><FaHeart className="icons"/> Favorites</Link> }

          {iconOption === "Finder1" ? <Link to="/home" className="links"><FaMagnifyingGlass className="icons"/> Food Finder</Link>
          : iconOption === "Results1" ? <Link to="/results" className="links"><FaMagnifyingGlass className="icons"/> Food Finder</Link>
          : <Link to="/disclaimer" className="links"><FaTriangleExclamation className="icons"/> Disclaimer</Link> }
          
          {iconOption === "Finder2" ? <Link to="/home" className="links"><FaMagnifyingGlass className="icons"/> Food Finder</Link> 
          : iconOption === "Results2" ? <Link to="/results" className="links"><FaMagnifyingGlass className="icons"/> Food Finder</Link>
          : <Link to="/contact" className="links"><FaEnvelope className="icons"/> Contact Us</Link> }
          Old code example <Link to="/profile" className="no-hyperlink"><FaUser /> Profile</Link>
          */}
          <Link to="/profile" className={`links ${iconOption==="Profile" ? "profile" : ""}`}><FaUserCircle className="icons"/> Profile</Link>
          <Link to="/favorites" className={`links ${iconOption==="Favorites" ? "favorites" : ""}`}><FaHeart className="icons"/> Favorites</Link>
          <Link to="/disclaimer" className={`links ${iconOption==="Disclaimer" ? "disclaimer" : ""}`}><FaTriangleExclamation className="icons"/> Disclaimer</Link>
          <Link to="/contact" className={`links ${iconOption==="Contact" ? "contact" : ""}`}><FaEnvelope className="icons"/> Contact Us</Link>
          {finderOption === "Results" ? <Link to="/results" className={`links ${iconOption==="Finder" ? "finder" : ""}`}><FaMagnifyingGlass className="icons"/> Food Finder</Link>
          : <Link to="/home" className={`links ${iconOption==="Finder" ? "finder" : ""}`}><FaMagnifyingGlass className="icons"/> Food Finder</Link>}
        </div>
      </div>
    </aside>
  );
}

export default SettingsSidebar;