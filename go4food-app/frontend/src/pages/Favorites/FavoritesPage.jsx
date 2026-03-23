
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
    <div>
        <div className="favorites-background" />
        <SettingsSidebar
            settingsOpen={settingsOpen}
            setSettingsOpen={setSettingsOpen}
            finderOption={source === "Results" ? "Results" : "Finder3"}
            iconOption="Favorites"
        />
        <button onClick={() => {setSettingsOpen(!settingsOpen)}}
            className={"settings-button"}>
            <Hamburger />
        </button>
        <div className="favorites-text">
            <h1>Favorites Page</h1>
            <p>This is where your favorite searches will be displayed.</p>
            <p>Coming Soon!</p>
        </div>
    </div>
  );
}

export default FavoritesPage;