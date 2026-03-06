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
      {/*Using conditional to change which button is listed. Switches between profile and finder */}
      {iconOption === "Finder" ? <Link to="/home" className="no-hyperlink"><FaMagnifyingGlass /> Food Finder</Link> 
      :<Link to="/profile" className="no-hyperlink"><FaUser /> Profile</Link> }
      <p> <FaHeart /> Favorites</p>
      <p> <FaTriangleExclamation /> Disclaimer</p>
      <p> <FaEnvelope /> Contact Us</p>
       {/* Old code example <Link to="/profile" className="no-hyperlink"><FaUser /> Profile</Link>*/}
    </aside>
  );
}

export default SettingsSidebar;