
import './FavoritesPage.css';
import SettingsSidebar from '../../components/SettingsSidebar';
import Hamburger from '../../components/Hamburger';
import { useState, useEffect } from 'react';

function FavoritesPage() {
    const [settingsOpen, setSettingsOpen] = useState(false);

    const [source, setSource] = useState(() => sessionStorage.getItem("settingsPathOption") || "home");
        useEffect(() => {
            const saved = sessionStorage.getItem("lastFinderSource");
            if (saved) setSource(saved);
    }, []);

  return (
    <div className="favoritesPage">
      {/* <div className="favorites-background" /> */}
      <SettingsSidebar
        settingsOpen={settingsOpen}
        setSettingsOpen={setSettingsOpen}
        finderOption={source === "Results" ? "Results" : "Finder3"}
        iconOption="Favorites"
      />
      <button onClick={() => { setSettingsOpen(!settingsOpen); }}
        className="settings-button">
        <Hamburger />
      </button>

      <div className="favorites-card">
        <span className="favorites-icon">♡</span>
        <h1 className="favorites-title">Favorites</h1>
        <p className="favorites-description">
          Your saved menu items and restaurants will appear here.
        </p>
        <span className="favorites-coming-soon">Coming Soon</span>
      </div>
    </div>
  );
}

export default FavoritesPage;