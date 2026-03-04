/* File contains the Profile page, so everthing to show the user their profile */
import './ProfilePage.css';
import { useState, useEffect, use } from 'react';
import SettingsSidebar from '../components/SettingsSidebar';
import Hamburger from '../components/Hamburger';
import PopUp from '../components/PopUp';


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

    const [identifier, setIdentifier] = useState("");
    const [passwordSignIn, setSignInPassword] = useState("");

    {/* This function is used to keep track of what filters are selected */}
    const handleChange = (e) => {
        const { name, checked } = e.target;
        setFilters((prev) => ({...prev, [name]: checked}));
    };

    {/*These functions below are all used to update the state of the respective form*/}
    const handleFirstName = (e) => {
        const { value } = e.target;
        setFirstName(value);
    }

    const handleLastName = (e) => {
        const { value } = e.target;
        setLastName(value);
    }

    const handleCreateEmail = (e) => {
        const { value } = e.target;
        setCreateEmail(value);
    }

    const handleCreateUsername = (e) => {
        const { value } = e.target;
        setCreateUsername(value);
    }

    const handleCreatePassword = (e) => {
        const { value } = e.target;
        setCreatePassword(value);
    }

    {/*Handle submit for creating an account is to send the form data 
        to the backend when user deems info fit*/}
    function handleCreateSubmit() {  
        alert(`First Name: ${firstName}, Last Name: ${lastName},
             Email: ${emailCreate}, Username: ${usernameCreate}, Password: ${passwordCreate}`);
    }

    {/* These functions are used for sign in purposes*/}
    const handleSignInIdentifier = (e) => {
        const { value } = e.target;
        setIdentifier(value);
    }

    const handleSignInPassword = (e) => {
        const { value } = e.target;
        setSignInPassword(value);
    }

    {/* Send info to the backend when user tries to sign in */}
    function handleSignInSubmit() {
        alert(`Identifier: ${identifier}, Password: ${passwordSignIn}`);
    }

    {/*This is used to display the selected filters, will remove later*/}
    const selectedItems = Object.keys(filters).filter(
        (key) => filters[key]
    );

    useEffect(() => {
        setTimeout(() => {
            setTimedPopup(true);
        }, 1000);
    }, []);

    return (
        <div className ="profilePage">
            <h1 className = "profileGap">Profile Page</h1>
            <SettingsSidebar
                settingsOpen={settingsOpen}
                setSettingsOpen={setSettingsOpen}
                iconOption = "Finder"
            />
            <button onClick={() => {setSettingsOpen(!settingsOpen)}}
                className="settings-button">
                <Hamburger />
            </button>

            <button onClick={() => {setButtonPopup(true); setSignInPopup(false);}} 
                className={`create-account-button 
                ${buttonPopup ? "" : timedPopup ? "hidden" : "active"}`}>
                Create Account
            </button>

            <PopUp trigger={timedPopup} setTrigger={setTimedPopup} type="prompt">
                <h3>Sign in or Create an Account to use Preset Filter Preferences</h3>
            </PopUp>
            {/* PopUp for creating an account */}
            <PopUp trigger={buttonPopup} setTrigger={setButtonPopup} type="create">
                <form onSubmit={handleCreateSubmit}>
                    <h2>Create an Account</h2>
                    <label>
                        <input
                            type="text"
                            value={firstName}
                            placeholder = "First Name"
                            onChange={handleFirstName}
                        />
                    </label>
                    <label>
                        <input
                            type="text"
                            value={lastName}
                            placeholder = "Last Name"
                            onChange={handleLastName}
                        />
                    </label>
                    <label>
                        <input
                            type="text"
                            required
                            value={emailCreate}
                            placeholder = "Email"
                            onChange={handleCreateEmail}
                        />
                    </label>
                    <label>
                        <input
                            type="text"
                            required
                            value={usernameCreate}
                            placeholder = "Username"
                            onChange={handleCreateUsername}
                        />
                    </label>
                    <label>
                        <input
                            type="password"
                            required
                            value={passwordCreate}
                            placeholder = "Password"
                            onChange={handleCreatePassword}
                        />
                    </label>
                    <button type="submit">
                        Submit
                    </button>
                    {/* Remove later, just to show what is being inputted in the form */}
                    {firstName && lastName && email && username && password && 
                    <p>Info: {firstName} {lastName} {email} {username} {password}</p>}
                </form>
            </PopUp>

            <button onClick={() => {setSignInPopup(true); setButtonPopup(false);}} 
                className={`sign-in-button 
                ${signInPopup ? "" : timedPopup ? "hidden" : "active"}`}>
                Sign in
            </button>

            {/* PopUp for signing in */}
            <PopUp trigger={signInPopup} setTrigger={setSignInPopup} type="sign-in">
                <form onSubmit={handleSignInSubmit}>
                    <h2>Sign in to your Account</h2>
                    <label>
                        <input
                            type="text"
                            required
                            value={identifier}
                            placeholder = "Username or Email"
                            onChange={handleSignInIdentifier}
                        />
                    </label>
                        <label>
                            <input
                                type="password"
                                required
                                value={passwordSignIn}
                                placeholder = "Password"
                                onChange={handleSignInPassword}
                            />
                    </label>
                    <button type="submit">
                        Submit
                    </button>
                </form>
            </PopUp>
            <div className ="checkbox-section">
                <div className ="column">
                    <h3 className ="gapReduce">Dietary Restrictions: </h3>
                    <label>
                        <input
                            type="checkbox"
                            name="Pescatarian"
                            checked={filters.Pescatarian}
                            onChange={handleChange}
                        />
                        Pescatarian
                    </label>

                    <label>
                        <input
                        type="checkbox"
                        name="Vegetarian"
                        checked={filters.Vegetarian}
                        onChange={handleChange}
                        />
                        Vegetarian
                    </label>

                    <label>
                        <input
                        type="checkbox"
                        name="Vegan"
                        checked={filters.Vegan}
                        onChange={handleChange}
                        />
                        Vegan
                    </label>

                    <label>
                        <input
                        type="checkbox"
                        name="LactoseIntolerant"
                        checked={filters.LactoseIntolerant}
                        onChange={handleChange}
                        />
                        Lactose Intolerant
                    </label>

                    <label>
                        <input
                        type="checkbox"
                        name="GlutenFree"
                        checked={filters.GlutenFree}
                        onChange={handleChange}
                        />
                        Gluten Free
                    </label>
                </div>
                <div className ="column">
                    <h3 className ="gapReduce">Allergens: </h3>
                    <label>
                        <input
                        type="checkbox"
                        name="Peanut"
                        checked={filters.Peanut}
                        onChange={handleChange}
                        />
                        Peanut
                    </label>

                    <label>
                        <input
                        type="checkbox"
                        name="TreeNut"
                        checked={filters.TreeNut}
                        onChange={handleChange}
                        />
                        Tree Nuts
                    </label>

                    <label>
                        <input
                        type="checkbox"
                        name="Fish"
                        checked={filters.Fish}
                        onChange={handleChange}
                        />
                        Fish
                    </label>

                    <label>
                        <input
                        type="checkbox"
                        name="Shellfish"
                        checked={filters.Shellfish}
                        onChange={handleChange}
                        />
                        Shellfish
                    </label>

                    <label>
                        <input
                        type="checkbox"
                        name="Seasame"
                        checked={filters.Seasame}
                        onChange={handleChange}
                        />
                        Seasame
                    </label>

                    <label>
                        <input
                        type="checkbox"
                        name="Milk"
                        checked={filters.Milk}
                        onChange={handleChange}
                        />
                        Milk
                    </label>

                    <label>
                        <input
                        type="checkbox"
                        name="Eggs"
                        checked={filters.Eggs}
                        onChange={handleChange}
                        />
                        Eggs
                    </label>

                    <label className ="boldText">
                        <input
                        type="checkbox"
                        name="Soybeans"
                        checked={filters.Soybeans}
                        onChange={handleChange}
                        />
                        Soybeans
                    </label>

                    <label>
                        <input
                        type="checkbox"
                        name="Wheat"
                        checked={filters.Wheat}
                        onChange={handleChange}
                        />
                        Wheat
                    </label>
                       
                </div>
            </div>
            {/*Used to display selection, will remove later*/}
            {selectedItems.length > 0 && (
                <p>Selected: {selectedItems.join(", ")}</p>
            )}
        </div>
    );
}

export default ProfilePage;