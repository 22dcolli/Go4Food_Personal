/* File contains the Profile page, so everthing to show the user their profile */
import './ProfilePage.css';
import { useState } from 'react';
import SettingsSidebar from '../components/SettingsSidebar';
import Hamburger from '../components/Hamburger';
import PopUp from '../components/PopUp';


function ProfilePage() {
    const [filters, setFilters] = useState({});
    const [settingsOpen, setSettingsOpen] = useState(false);
    const [buttonPopup, setButtonPopup] = useState(false);
    const [signInPopup, setSignInPopup] = useState(false);
    const [firstName, setFirstName] = useState("");
    const [lastName, setLastName] = useState("");
    const [email, setEmail] = useState("");
    const [username, setUsername] = useState("");
    const [password, setPassword] = useState("");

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

    const handleEmail = (e) => {
        const { value } = e.target;
        setEmail(value);
    }

    const handleUsername = (e) => {
        const { value } = e.target;
        setUsername(value);
    }

    const handlePassword = (e) => {
        const { value } = e.target;
        setPassword(value);
    }

    {/*Handle submit is to send the form data to the backend when user deems info fit*/}
    function handleSubmit() {  
        alert(`First Name: ${firstName}, Last Name: ${lastName},
             Email: ${email}, Username: ${username}, Password: ${password}`);
    }

    {/*This is used to display the selected filters, will remove later*/}
    const selectedItems = Object.keys(filters).filter(
        (key) => filters[key]
    );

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
                className={`create-account-button ${buttonPopup ? "" : "active"}`}>
                Create Account
            </button>
            <PopUp trigger={buttonPopup} setTrigger={setButtonPopup} type="create">
                <h2>Create an Account</h2>
                <label>
                    First Name:
                    <input
                        type="text"
                        value={firstName}
                        onChange={handleFirstName}
                    />
                </label>
                <label>
                    Last Name:
                    <input
                        type="text"
                        value={lastName}
                        onChange={handleLastName}
                    />
                </label>
                <label>
                    Email:
                    <input
                        type="text"
                        value={email}
                        onChange={handleEmail}
                    />
                </label>
                <label>
                    Username:
                    <input
                        type="text"
                        value={username}
                        onChange={handleUsername}
                    />
                </label>
                <label>
                    Password:
                    <input
                        type="password"
                        value={password}
                        onChange={handlePassword}
                    />
                </label>
                <button onClick={() => {handleSubmit()}}>
                    Submit
                </button>
                {firstName && lastName && <p>Info: {firstName} {lastName}</p>}
            </PopUp>
            <button onClick={() => {setSignInPopup(true); setButtonPopup(false);}} 
                className={`sign-in-button ${signInPopup ? "" : "active"}`}>
                Sign in
            </button>
            <PopUp trigger={signInPopup} setTrigger={setSignInPopup} type="sign-in">
                <h2>Sign in to your Account</h2>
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