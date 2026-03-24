{/* This page has our contact information, as well as an about us section */}

import './ContactPage.css';
import SettingsSidebar from '../../components/SettingsSidebar';
import Hamburger from '../../components/Hamburger';
import { useState, useEffect } from 'react';

function ContactPage(){
    const [settingsOpen, setSettingsOpen] = useState(false);
    const emailAddress = "go4foodcontact@gmail.com";
    const [source, setSource] = useState(() => sessionStorage.getItem("settingsPathOption") || "home");
        useEffect(() => {
            const saved = sessionStorage.getItem("lastFinderSource");
            if (saved) setSource(saved);
    }, []);
    return (
        <div className="contact-page">
            <div className="contact-background" />
            <SettingsSidebar
                settingsOpen={settingsOpen}
                setSettingsOpen={setSettingsOpen}
                finderOption={source === "Results" ? "Results" : "Finder2"}
                iconOption="Contact"
            />
            <button onClick={() => {setSettingsOpen(!settingsOpen)}}
                className={"settings-button"}>
                <Hamburger />
            </button>
            <h1>Contact Us</h1>
            <div className="contact-info">
                <p>If you have any questions, feedback, or concerns about our app, please feel free to reach out to us. We value your input and are here to assist you.</p>
                <p>Email: <a href={`mailto:${emailAddress}`}>{emailAddress}</a></p>
            </div>
        </div>
    );
}

export default ContactPage;