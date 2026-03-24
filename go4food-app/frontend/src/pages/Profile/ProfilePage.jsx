/* File contains the Profile page, so everything to show the user their profile */
import './ProfilePage.css';
import { useState, useEffect } from 'react';
import SettingsSidebar from '../../components/SettingsSidebar';
import Hamburger from '../../components/Hamburger';
import PopUp from '../../components/PopUp';
import { userCredentials, createUser, updateUserAllergens, getUserAllergens } from '../../api/client';
import { AiFillEye, AiFillEyeInvisible } from "react-icons/ai"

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
            <h1 className="profileGap">Profile Page</h1>

            {/* Temporailiy removing these buttons, if we have time
                look into how to save preferences  
            <button onClick={preference1} className="preference-button">
                Preference 1
            </button>
            <button onClick={preference2} className="preference-button">
                Preference 2
            </button>
            <button onClick={preference3} className="preference-button">
                Preference 3
            </button> */}  
            {isLoggedIn && (
                <button onClick={handleSavePreferences} className="save-preferences-button">
                    Save Preferences
                </button>
            )}

            <SettingsSidebar
                settingsOpen={settingsOpen}
                setSettingsOpen={setSettingsOpen}
                finderOption={source === "Results" ? "Results" : "Finder"}
                iconOption="Profile"
            />

            <button onClick={() => { setSettingsOpen(!settingsOpen); }}
                className={"settings-button"}>
                <Hamburger />
            </button>

            { !isLoggedIn && (
                <button onClick={() => { setButtonPopup(true); setSignInPopup(false); }}
                    className={`create-account-button 
                    ${buttonPopup ? "" : timedPopup ? "hidden" : "active"}`}>
                    Create Account
                </button>
            )}

            {/* PopUp for prompting user to sign in or create an account
            type = prompt tells the popup what classname it needs, which is what changed
            how the timed popup looks specifically */}
            <PopUp trigger={timedPopup} setTrigger={setTimedPopup} type="prompt">
                <h3>Sign in or Create an Account to save filter preferences</h3>
                <button onClick={() => { setButtonPopup(true); setSignInPopup(false); setTimedPopup(false); }}
                    className="prompt-account-button">
                    Create Account
                </button>
                <button onClick={() => { setSignInPopup(true); setButtonPopup(false); setTimedPopup(false); }}
                    className={"prompt-sign-button"}>
                    Sign in
                </button>
            </PopUp>

            {/* PopUp for creating an account, type = create tells the popup
            what classname to use which changes the way the create prompt looks */}
            <PopUp trigger={buttonPopup} setTrigger={setButtonPopup} type="create">
                <form onSubmit={handleCreateSubmit}>
                    <h2>Create an Account</h2>
                    <div className="input-columns">
                        <label>
                            <input
                                type="text"
                                className = "entry-form"
                                value={firstName}
                                placeholder="First Name"
                                onChange={handleFirstName}
                            />
                        </label>
                        <label>
                            <input
                                type="text"
                                className = "entry-form"
                                value={lastName}
                                placeholder="Last Name"
                                onChange={handleLastName}
                            />
                        </label>
                        <label>
                            <input
                                type="text"
                                required
                                className = "entry-form"
                                value={emailCreate}
                                placeholder="Email*"
                                onChange={handleCreateEmail}
                            />
                        </label>
                        <label>
                            <input
                                type="text"
                                className = "entry-form"
                                value={usernameCreate}
                                placeholder="Username"
                                onChange={handleCreateUsername}
                            />
                        </label>
                        <label className = "password-label">
                            <input
                                type={showPassword ? "text" : "password"}
                                required
                                className = "entry-form"
                                value={passwordCreate}
                                placeholder="Password*"
                                onChange={handleCreatePassword}
                            />
                            <span className="eye" onClick={togglePasswordVisibility}>
                                {showPassword ? <AiFillEye className = "eye-icon"/> 
                                : <AiFillEyeInvisible className = "eye-icon"/>}
                            </span>
                        </label>
                        <label className = "password-label">
                            <input
                                type={showConfirmPassword ? "text" : "password"}
                                required
                                className = "entry-form"
                                value={confirmPassword}
                                placeholder="Confirm Password*"
                                onChange={handleConfirmPassword}
                            />
                            <span className="eye" onClick={toggleConfirmPasswordVisibility}>
                                {showConfirmPassword ? <AiFillEye className = "eye-icon"/> 
                                : <AiFillEyeInvisible className = "eye-icon"/>}
                            </span>
                        </label>
                    </div>
                    <button type="submit" className="submit-create-button">
                        Create Account
                    </button>

                    {/* Remove later, just to show what is being inputted in the form */}
                    {firstName && lastName && emailCreate && usernameCreate &&
                        <p>Info: {firstName} {lastName} {emailCreate} {usernameCreate}</p>}
                </form>
            </PopUp>

            { !isLoggedIn && (
                <button onClick={() => { setSignInPopup(true); setButtonPopup(false); }}
                    className={`sign-in-button 
                    ${signInPopup ? "" : timedPopup ? "hidden" : "active"}`}>
                    Sign in
                </button>
            )}

            {/* PopUp for signing in, type = sign in tells the pop up what classname to use 
            which controls the way the sign in popup will look*/}
            <PopUp trigger={signInPopup} setTrigger={setSignInPopup} type="sign-in">
                <form onSubmit={handleSignInSubmit}>
                    <h2>Sign in to your Account</h2>
                    <div className="input-columns">
                        <label>
                            <input
                                type="text"
                                required
                                className="entry-form"
                                value={emailSignIn}
                                placeholder="Email*"
                                onChange={handleSignInEmail}
                            />
                        </label>
                        <label className = "password-label">
                            <input
                                type={showSignInPassword ? "text" : "password"}
                                required
                                className="entry-form"
                                value={passwordSignIn}
                                placeholder="Password*"
                                onChange={handleSignInPassword}
                            />
                            <span className="eye" onClick={toggleSignInPasswordVisibility}>
                                {showSignInPassword ? <AiFillEye className = "eye-icon"/> 
                                : <AiFillEyeInvisible className = "eye-icon"/>}
                            </span>
                        </label>
                    </div>
                    <button type="submit" className="submit-signin-button">
                        Sign In
                    </button>
                </form>
            </PopUp>

            <div className="checkbox-section">
                <div className="column">
                    <h3 className="gapReduce">Dietary Restrictions: </h3>
                    <label>
                        <input
                            type="checkbox"
                            name="Pescatarian"
                            checked={filters.Pescatarian || false}
                            onChange={handleChange}
                        />
                        Pescatarian
                    </label>

                    <label>
                        <input
                            type="checkbox"
                            name="Vegetarian"
                            checked={filters.Vegetarian || false}
                            onChange={handleChange}
                        />
                        Vegetarian
                    </label>

                    <label>
                        <input
                            type="checkbox"
                            name="Vegan"
                            checked={filters.Vegan || false}
                            onChange={handleChange}
                        />
                        Vegan
                    </label>

                    <label>
                        <input
                            type="checkbox"
                            name="LactoseIntolerant"
                            checked={filters.LactoseIntolerant || false}
                            onChange={handleChange}
                        />
                        Lactose Intolerant
                    </label>

                    <label>
                        <input
                            type="checkbox"
                            name="GlutenFree"
                            checked={filters.GlutenFree || false}
                            onChange={handleChange}
                        />
                        Gluten Free
                    </label>
                </div>

                <div className="column">
                    <h3 className="gapReduce">Allergens: </h3>
                    <label>
                        <input
                            type="checkbox"
                            name="Peanut"
                            checked={filters.Peanut || false}
                            onChange={handleChange}
                        />
                        Peanut
                    </label>

                    <label>
                        <input
                            type="checkbox"
                            name="TreeNut"
                            checked={filters.TreeNut || false}
                            onChange={handleChange}
                        />
                        Tree Nuts
                    </label>

                    <label>
                        <input
                            type="checkbox"
                            name="Fish"
                            checked={filters.Fish || false}
                            onChange={handleChange}
                        />
                        Fish
                    </label>

                    <label>
                        <input
                            type="checkbox"
                            name="Shellfish"
                            checked={filters.Shellfish || false}
                            onChange={handleChange}
                        />
                        Shellfish
                    </label>

                    <label>
                        <input
                            type="checkbox"
                            name="Seasame"
                            checked={filters.Seasame || false}
                            onChange={handleChange}
                        />
                        Seasame
                    </label>

                    <label>
                        <input
                            type="checkbox"
                            name="Dairy"
                            checked={filters.Dairy || false}
                            onChange={handleChange}
                        />
                        Milk
                    </label>

                    <label>
                        <input
                            type="checkbox"
                            name="Eggs"
                            checked={filters.Eggs || false}
                            onChange={handleChange}
                        />
                        Eggs
                    </label>

                    <label>
                        <input
                            type="checkbox"
                            name="Soybeans"
                            checked={filters.Soybeans || false}
                            onChange={handleChange}
                        />
                        Soybeans
                    </label>

                    <label>
                        <input
                            type="checkbox"
                            name="Wheat"
                            checked={filters.Wheat || false}
                            onChange={handleChange}
                        />
                        Wheat
                    </label>
                </div>
            </div>

            { isLoggedIn && (
                <button onClick={handleLogOut} className="log-out-button">
                    Log Out
                </button>
            )}

            {/* Used to display selection, will remove later */}
            {selectedItems.length > 0 && (
                <p>Selected: {selectedItems.join(", ")}</p>
            )}
        </div>
    );
}

export default ProfilePage;