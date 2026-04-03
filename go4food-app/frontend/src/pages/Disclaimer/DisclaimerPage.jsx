{/* This page will contain our disclaimer for the app*/}

import './DisclaimerPage.css';
import SettingsSidebar from '../../components/SettingsSidebar';
import Hamburger from '../../components/Hamburger';
import { useState, useEffect } from 'react';

function DisclaimerPage() {
    const [settingsOpen, setSettingsOpen] = useState(false);
    const emailAddress = "go4foodcontact@gmail.com";
    const [source, setSource] = useState(() => sessionStorage.getItem("settingsPathOption") || "home");
        useEffect(() => {
            const saved = sessionStorage.getItem("lastFinderSource");
            if (saved) setSource(saved);
    }, []);
    return (
        <div className="disclaimerPage">
            <div className="disclaimer-background" />
            <SettingsSidebar 
                settingsOpen={settingsOpen} 
                setSettingsOpen={setSettingsOpen} 
                finderOption={source === "Results" ? "Results" : "Finder1"}
                iconOption="Disclaimer"
            />
            <button onClick={() => {setSettingsOpen(!settingsOpen)}}
                className={"settings-button"}>
                <Hamburger />
            </button>
            <div className="disclaimer-card">
                <h1 className="disclaimer-title">Disclaimer</h1>
                <p className="disclaimer-subtitle">Last updated: Spring 2025</p>
                <p className="disclaimer-section">
                    This application was developed as part of a senior design school project.
                    It is intended for academic and demonstrative purposes.
                    Some features that may normally be expected in a full production app
                    (such as favorites, saved preferences, or additional filtering tools)
                    may not be available.
                </p>
                <p className="disclaimer-section">
                    This application collects allergen and menu information <b>automatically</b> from
                    publicly available sources. Because of this, displayed information may <b>not</b> always be completely accurate.
                    Users should <b>verify</b> allergen and ingredient information directly with the restaurant prior to consumption.
                    This app should not be relied upon as the sole source of allergen information.
                </p>
                <p className="disclaimer-section">
                    If you are a company representative and would like your restaurant to be excluded from data acquisition,
                    please contact us at <a href={`mailto:${emailAddress}`}>{emailAddress}</a>.
                </p>
            </div>
        </div>
    );
}



export default DisclaimerPage;