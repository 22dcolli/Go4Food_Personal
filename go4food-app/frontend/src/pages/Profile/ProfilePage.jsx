/* File contains the Profile page, so everything to show the user their profile */
import './ProfilePage.css';
import { useState, useEffect } from 'react';
import SettingsSidebar from '../../components/SettingsSidebar';
import Hamburger from '../../components/Hamburger';
import PopUp from '../../components/PopUp';
import { userCredentials, createUser, updateUserAllergens, getUserAllergens } from '../../api/client';
import { AiFillEye, AiFillEyeInvisible } from "react-icons/ai"
import gopherSvg from '../../assets/gopher.svg'

function ProfilePage() {
    const [filters, setFilters] = useState({});
    const [settingsOpen, setSettingsOpen] = useState(false);
    const [buttonPopup, setButtonPopup] = useState(false);
    const [signInPopup, setSignInPopup] = useState(false);
    const [timedPopup, setTimedPopup] = useState(false);
    const [firstName, setFirstName] = useState("");
    const [lastName, setLastName] = useState("");
    const [emailCreate, setCreateEmail] = useState("");
    const [usernameCreate, setCreateUsername] = useState("");
    const [passwordCreate, setCreatePassword] = useState("");
    const [confirmPassword, setConfirmPassword] = useState("");

    const [emailSignIn, setSignInEmail] = useState("");
    const [passwordSignIn, setSignInPassword] = useState("");

    /* Stored in session storage to keep the user logged in */
    const [isLoggedIn, setIsLoggedIn] = useState(() => {
        return sessionStorage.getItem("isLoggedIn") === "true";
    });

    /* This function is used to keep track of what filters are selected */
    const handleChange = (e) => {
        const { name, checked } = e.target;
        setFilters((prev) => ({ ...prev, [name]: checked }));
    };

    /* These functions below are all used to update the state of the respective form */
    const handleFirstName = (e) => {
        const { value } = e.target;
        setFirstName(value);
    };

    const handleLastName = (e) => {
        const { value } = e.target;
        setLastName(value);
    };

    const handleCreateEmail = (e) => {
        const { value } = e.target;
        setCreateEmail(value);
    };

    const handleCreateUsername = (e) => {
        const { value } = e.target;
        setCreateUsername(value);
    };

    const handleCreatePassword = (e) => {
        const { value } = e.target;
        setCreatePassword(value);
    };

    const handleConfirmPassword = (e) => {
        const { value } = e.target;
        setConfirmPassword(value);
    };

    /* Handle submit for creating an account */
    async function handleCreateSubmit(e) {
        e.preventDefault();
        try {
            await createUser(emailCreate, passwordCreate, firstName, lastName);
            const data = await userCredentials(emailCreate, passwordCreate);
            sessionStorage.setItem("token", data.token);
            setIsLoggedIn(true);
            sessionStorage.setItem("isLoggedIn", "true");
            setTimedPopup(false);
            setButtonPopup(false);
            setFirstName("");
            setLastName("");
            setCreateUsername("");
            setCreateEmail("");
            setCreatePassword("");
            setConfirmPassword("");
        } catch (err) {
            alert("Failed to create account. Please try again.");
        }
        
    }

    /* These functions are used for sign in purposes */
    const handleSignInEmail = (e) => {
        const { value } = e.target;
        setSignInEmail(value);
    };

    const handleSignInPassword = (e) => {
        const { value } = e.target;
        setSignInPassword(value);
    };

    /* Send info to the backend when user tries to sign in */
    async function handleSignInSubmit(e) {
        e.preventDefault();
        try {
            const data = await userCredentials(emailSignIn, passwordSignIn);
            sessionStorage.setItem("token", data.token);
            sessionStorage.setItem("isLoggedIn", "true");
            setIsLoggedIn(true);
            setSignInPopup(false);
            setTimedPopup(false);
            setSignInEmail("");
            setSignInPassword("");
        } catch (err) {
            alert("Failed to sign in. Please check your credentials and try again.");
        }
    }

    /* This is used to display the selected filters, will remove later */
    const selectedItems = Object.keys(filters).filter(
        (key) => filters[key]
    );

    function handleLogOut() {
        sessionStorage.removeItem("token");
        sessionStorage.setItem("isLoggedIn", "false");
        setIsLoggedIn(false);
        setButtonPopup(false);
        setSignInPopup(false);
        setFilters({});
    }

    {/* These functions are for the password eyes, to toggle the visibility
        of the passwords for create and sign in*/}
    const [showPassword, setShowPassword] = useState(false);
    const togglePasswordVisibility = () => {
        setShowPassword(!showPassword);
    }

    const [showConfirmPassword, setShowConfirmPassword] = useState(false);
    const toggleConfirmPasswordVisibility = () => {
        setShowConfirmPassword(!showConfirmPassword);
    }

    const [showSignInPassword, setShowSignInPassword] = useState(false);
    const toggleSignInPasswordVisibility = () => {
        setShowSignInPassword(!showSignInPassword);
    }

    /* Use these functions to handle preference selections
        Right now we don't have multiple preferences, enable when we do. 
    function preference1() {
        alert("Preference 1");
    }

    function preference2() {
        alert("Preference 2");
    }

    function preference3() {
        alert("Preference 3");
    } */

    /* Logic and button to save preferences */
    const handleSavePreferences = async () => {
        // Check if the user is logged in, if not show alert
        if (!isLoggedIn) {
            alert("Please sign in to save preferences.");
            return;
        }
        try {
            // Get JWT token, then decode to get the user's id so we are able to save the preferences
            const token = sessionStorage.getItem("token");
            const payload = JSON.parse(atob(token.split('.')[1]));
            const userId = payload.user_id;

            // Map the items with the allergen mapped to the user id and send to the backend to update profile information
            const allergens = selectedItems.map(name => ({ user_id: userId, allergen_name: name }));
            await updateUserAllergens(userId, allergens);
            alert("Preferences saved successfully!");
        } catch (err) {
            alert("Failed to save preferences. Please try again.");
        }
    };

    useEffect(() => {
        if (!isLoggedIn) {
            const timer = setTimeout(() => {
                setTimedPopup(true);
            }, 100);
            return () => clearTimeout(timer);
        }
    }, [isLoggedIn]);

    useEffect(() => {
        // If the user is logged in
        if (isLoggedIn) {
            // Get JWT token, decode to get user id
            const token = sessionStorage.getItem("token");

            // If there is no token, return since no user is fully signed in yet
            if (!token) {
                console.log("No token found, user might not be logged in.");
                return;
            }

            const payload = JSON.parse(atob(token.split('.')[1]));
            const userId = payload.user_id;

            // Query for the user's allergens from backend
            getUserAllergens(userId).then(allergens => {
                const savedAllergens = {};
                // Get the allergens that are saved
                allergens.forEach(allergen => {
                    savedAllergens[allergen.allergen_name] = true;
                });
                // Set the filters to the user's saved allergens
                setFilters(savedAllergens);
            }).catch(err => {
                console.error("Failed to fetch user allergens:", err);
            });
        }
    }, [isLoggedIn]);

    const [source, setSource] = useState(() => sessionStorage.getItem("settingsPathOption") || "home");
        useEffect(() => {
            const saved = sessionStorage.getItem("lastFinderSource");
            if (saved) setSource(saved);
    }, []);

    return (
        <div className="profilePage">
            {!isLoggedIn && <div className="locked-overlay" />}

            <SettingsSidebar
                settingsOpen={settingsOpen}
                setSettingsOpen={setSettingsOpen}
                finderOption={source === "Results" ? "Results" : "Finder"}
                iconOption="Profile"
            />

            <button onClick={() => { setSettingsOpen(!settingsOpen); }}
                className="settings-button profile-mobile-settings-button">
                <Hamburger />
            </button>

            {isLoggedIn && (
                <button onClick={handleLogOut} className="log-out-button">
                    Log Out
                </button>
            )}

            {!isLoggedIn && (
                <button onClick={() => { setButtonPopup(true); setSignInPopup(false); }}
                    className={`create-account-button ${buttonPopup ? "" : timedPopup ? "hidden" : "active"}`}>
                    Create Account
                </button>
            )}

            {!isLoggedIn && (
                <button onClick={() => { setSignInPopup(true); setButtonPopup(false); }}
                    className={`sign-in-button ${signInPopup ? "" : timedPopup ? "hidden" : "active"}`}>
                    Sign In
                </button>
            )}

            {/* Prompt popup */}
            <PopUp trigger={timedPopup} setTrigger={setTimedPopup} type="prompt">
                <h3>Sign in or create an account to save your preferences</h3>
                <button onClick={() => { setButtonPopup(true); setSignInPopup(false); setTimedPopup(false); }}
                    className="prompt-account-button">
                    Create Account
                </button>
                <button onClick={() => { setSignInPopup(true); setButtonPopup(false); setTimedPopup(false); }}
                    className="prompt-sign-button">
                    Sign In
                </button>
            </PopUp>

            {/* Create account popup */}
            <PopUp trigger={buttonPopup} setTrigger={setButtonPopup} type="create">
                <form onSubmit={handleCreateSubmit}>
                    <h2>Create an Account</h2>
                    <div className="input-columns">
                        <label>
                            <input type="text" className="entry-form" value={firstName}
                                placeholder="First Name" onChange={handleFirstName} />
                        </label>
                        <label>
                            <input type="text" className="entry-form" value={lastName}
                                placeholder="Last Name" onChange={handleLastName} />
                        </label>
                        <label>
                            <input type="text" required className="entry-form" value={emailCreate}
                                placeholder="Email*" onChange={handleCreateEmail} />
                        </label>
                        <label>
                            <input type="text" className="entry-form" value={usernameCreate}
                                placeholder="Username" onChange={handleCreateUsername} />
                        </label>
                        <label className="password-label">
                            <input type={showPassword ? "text" : "password"} required
                                className="entry-form" value={passwordCreate}
                                placeholder="Password*" onChange={handleCreatePassword} />
                            <span className="eye" onClick={togglePasswordVisibility}>
                                {showPassword ? <AiFillEye className="eye-icon" /> : <AiFillEyeInvisible className="eye-icon" />}
                            </span>
                        </label>
                        <label className="password-label">
                            <input type={showConfirmPassword ? "text" : "password"} required
                                className="entry-form" value={confirmPassword}
                                placeholder="Confirm Password*" onChange={handleConfirmPassword} />
                            <span className="eye" onClick={toggleConfirmPasswordVisibility}>
                                {showConfirmPassword ? <AiFillEye className="eye-icon" /> : <AiFillEyeInvisible className="eye-icon" />}
                            </span>
                        </label>
                    </div>
                    <button type="submit" className="submit-create-button">Create Account</button>
                </form>
            </PopUp>

            {/* Sign in popup */}
            <PopUp trigger={signInPopup} setTrigger={setSignInPopup} type="sign-in">
                <form onSubmit={handleSignInSubmit}>
                    <h2>Sign In</h2>
                    <div className="input-columns">
                        <label>
                            <input type="text" required className="entry-form" value={emailSignIn}
                                placeholder="Email*" onChange={handleSignInEmail} />
                        </label>
                        <label className="password-label">
                            <input type={showSignInPassword ? "text" : "password"} required
                                className="entry-form" value={passwordSignIn}
                                placeholder="Password*" onChange={handleSignInPassword} />
                            <span className="eye" onClick={toggleSignInPasswordVisibility}>
                                {showSignInPassword ? <AiFillEye className="eye-icon" /> : <AiFillEyeInvisible className="eye-icon" />}
                            </span>
                        </label>
                    </div>
                    <button type="submit" className="submit-signin-button">Sign In</button>
                </form>
            </PopUp>

            {/* Main profile card */}
            <div className="profile-card">
                <div className="profile-card-header">
                    <div className="profile-avatar"><img src={gopherSvg} alt="Go Gopher" /></div>
                    <div>
                        <h1 className="profile-title">My Profile</h1>
                        <p className="profile-subtitle">Manage your dietary preferences and allergens</p>
                    </div>
                </div>

                <div className="preferences-section">
                    <p className="preferences-section-title">Dietary Restrictions</p>
                    <div className="checkbox-grid">
                        <label><input type="checkbox" name="Pescatarian" checked={filters.Pescatarian || false} onChange={handleChange} />Pescatarian</label>
                        <label><input type="checkbox" name="Vegetarian" checked={filters.Vegetarian || false} onChange={handleChange} />Vegetarian</label>
                        <label><input type="checkbox" name="Vegan" checked={filters.Vegan || false} onChange={handleChange} />Vegan</label>
                        <label><input type="checkbox" name="LactoseIntolerant" checked={filters.LactoseIntolerant || false} onChange={handleChange} />Lactose Free</label>
                        <label><input type="checkbox" name="GlutenFree" checked={filters.GlutenFree || false} onChange={handleChange} />Gluten Free</label>
                    </div>
                </div>

                <div className="preferences-section">
                    <p className="preferences-section-title">Allergens</p>
                    <div className="checkbox-grid">
                        <label><input type="checkbox" name="Peanut" checked={filters.Peanut || false} onChange={handleChange} />Peanut</label>
                        <label><input type="checkbox" name="Tree Nut" checked={filters["Tree Nut"] || false} onChange={handleChange} />Tree Nuts</label>
                        <label><input type="checkbox" name="Fish" checked={filters.Fish || false} onChange={handleChange} />Fish</label>
                        <label><input type="checkbox" name="Shellfish" checked={filters.Shellfish || false} onChange={handleChange} />Shellfish</label>
                        <label><input type="checkbox" name="Sesame" checked={filters.Sesame || false} onChange={handleChange} />Sesame</label>
                        <label><input type="checkbox" name="Dairy" checked={filters.Dairy || false} onChange={handleChange} />Dairy</label>
                        <label><input type="checkbox" name="Eggs" checked={filters.Eggs || false} onChange={handleChange} />Eggs</label>
                        <label><input type="checkbox" name="Soy" checked={filters.Soy || false} onChange={handleChange} />Soy</label>
                        <label><input type="checkbox" name="Wheat" checked={filters.Wheat || false} onChange={handleChange} />Wheat/Gluten</label>
                    </div>
                </div>

                {selectedItems.length > 0 && (
                    <div className="selected-tags">
                        {selectedItems.map(item => (
                            <span key={item} className="selected-tag">{item}</span>
                        ))}
                    </div>
                )}

                {isLoggedIn && (
                    <div className="profile-card-footer">
                        <button onClick={handleSavePreferences} className="profile-save-btn">
                            Save Preferences
                        </button>
                    </div>
                )}
            </div>
        </div>
    );
}

export default ProfilePage;