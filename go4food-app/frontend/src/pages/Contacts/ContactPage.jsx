{/* This page has our contact information, as well as an about us section */}

import './ContactPage.css';
import SettingsSidebar from '../../components/SettingsSidebar';
import Hamburger from '../../components/Hamburger';
import { useState, useEffect } from 'react';

// Import the gopher illustration for the contact page.  To make the image
// feel more horizontal without distorting the character, we created a new
// asset (`gopher1_horizontal.png`) by extending the left and right edges of
// the original picture.  This file lives alongside this component so that
// it can be referenced relative to the code.
// Import the horizontal gopher image with full kitchen background.
// The asset (gopher1.png) is placed in this directory.
import gopher from './gopher1.png';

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
            {/*<div className="contact-background" />*/}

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
                className={"settings-button contact-mobile-settings-button"}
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

                {/* Illustration container: show only the gopher from the disclaimer page */}
                <div className="contact-image">
                    <img src={gopher} alt="Gopher illustration" className="contact-gopher" />
                </div>
            </div>
        </div>
    );
}

export default ContactPage;