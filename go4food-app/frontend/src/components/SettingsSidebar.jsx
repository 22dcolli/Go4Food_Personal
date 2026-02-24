import { FaUser } from 'react-icons/fa';
import { FaHeart } from 'react-icons/fa';
import { FaTriangleExclamation } from 'react-icons/fa6';
import { FaEnvelope } from 'react-icons/fa';
import { Link } from 'react-router-dom';
import './SettingsSidebar.css';

function SettingsSidebar({settingsOpen, setSettingsOpen}) {
  return (
    <aside className={`settingsBar ${settingsOpen ? "open" : ""}`}>
      <button onClick={()=> setSettingsOpen(false)} 
      className = "settings-close-button">
        Back
      </button>
      <p style = {{padding: "1rem"}}>Settings</p>
      <Link to="/profile" className="no-hyperlink"><FaUser /> Profile</Link>
      <p> <FaHeart /> Favorites</p>
      <p> <FaTriangleExclamation /> Disclaimer</p>
      <p> <FaEnvelope /> Contact Us</p>
    </aside> 
  );
}

export default SettingsSidebar;