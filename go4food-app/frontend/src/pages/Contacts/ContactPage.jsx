{/* This page has our contact information, as well as an about us section */}

import './ContactPage.css';
import SettingsSidebar from '../../components/SettingsSidebar';
import Hamburger from '../../components/Hamburger';
import { useState, useEffect } from 'react';

// Import the playful gopher illustration from the original UI.  The new design
// deliberately omits imagery, but to strike a balance between the two UIs
// we bring the character back.  Copying the PNG into this directory makes
// it easy to reference relative to this file.
import gopher from './gopherContact.png';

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
            {/* Background tint */}
            <div className="contact-background" />

            {/* Settings sidebar and hamburger are unchanged */}
            <SettingsSidebar
                settingsOpen={settingsOpen}
                setSettingsOpen={setSettingsOpen}
                finderOption={source === "Results" ? "Results" : "Finder2"}
                iconOption="Contact"
            />
            <button
                onClick={() => {
                    setSettingsOpen(!settingsOpen);
                }}
                className={"settings-button"}
            >
                <Hamburger />
            </button>

            {/* Layout wrapper: places the card and illustration side‑by‑side on large screens */}
            <div className="contact-layout">
                <div className="contact-card">
                    <h1 className="contact-title">Contact Us</h1>
                    <p className="contact-intro">
                        Have questions, feedback, or concerns about Go4Food? We'd love to hear from you.
                        Reach out and we'll do our best to get back to you promptly.
                    </p>
                    <div className="contact-email-card">
                        <span className="contact-email-icon">✉️</span>
                        <div>
                            <p className="contact-email-label">Email</p>
                            <a className="contact-email-link" href={`mailto:${emailAddress}`}>{emailAddress}</a>
                        </div>
                    </div>
                </div>

                {/* Illustration container: the gopher adds personality without overwhelming the content */}
                <div className="contact-image">
                    <img src={gopher} alt="Stressed gopher illustration" />
                </div>
            </div>
        </div>
    );
}

export default ContactPage;