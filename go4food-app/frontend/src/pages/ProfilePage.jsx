/* File contains the Profile page, so everthing to show the user their profile */
import { Link } from 'react-router-dom';
import './ProfilePage.css';
import { useState } from 'react';
import SettingsSidebar from '../components/SettingsSidebar';
import Hamburger from '../components/Hamburger';


function ProfilePage() {
    const [filters, setFilters] = useState({});
    const [settingsOpen, setSettingsOpen] = useState(false);

    {/* This function is used to keep track of what filters are selected */}
    const handleChange = (e) => {
        const { name, checked } = e.target;
        setFilters((prev) => ({...prev, [name]: checked}));
    };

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
            <div className ="checkbox-section">
                <div className ="checkbox-container">
                    <h3 className ="gapReduce">Dietary Restrictions: </h3>
                    <label>
                        <input
                            type="checkbox"
                            name="Nomeat"
                            checked={filters.nomeat}
                            onChange={handleChange}
                        />
                        No Meat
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

                    <h3 className ="gapReduce">Allergens: </h3>
                    <label>
                        <input
                        type="checkbox"
                        name="Peanut"
                        checked={filters.Peanut}
                        onChange={handleChange}
                        />
                        No Peanuts
                    </label>

                    <label>
                        <input
                        type="checkbox"
                        name="TreeNut"
                        checked={filters.TreeNut}
                        onChange={handleChange}
                        />
                        No Tree Nuts
                    </label>

                    <label>
                        <input
                        type="checkbox"
                        name="Fish"
                        checked={filters.Fish}
                        onChange={handleChange}
                        />
                        No Fish
                    </label>

                    <label>
                        <input
                        type="checkbox"
                        name="Shellfish"
                        checked={filters.Shellfish}
                        onChange={handleChange}
                        />
                        No Shellfish
                    </label>

                    <label>
                        <input
                        type="checkbox"
                        name="Seasame"
                        checked={filters.Seasame}
                        onChange={handleChange}
                        />
                        No Seasame
                    </label>

                    <label>
                        <input
                        type="checkbox"
                        name="Milk"
                        checked={filters.Milk}
                        onChange={handleChange}
                        />
                        No Milk
                    </label>

                    <label>
                        <input
                        type="checkbox"
                        name="Eggs"
                        checked={filters.Eggs}
                        onChange={handleChange}
                        />
                        No Eggs
                    </label>

                    <label className ="boldText">
                        <input
                        type="checkbox"
                        name="Soybeans"
                        checked={filters.Soybeans}
                        onChange={handleChange}
                        />
                        No Soybeans
                    </label>

                    <label>
                        <input
                        type="checkbox"
                        name="Wheat"
                        checked={filters.Wheat}
                        onChange={handleChange}
                        />
                        No Wheat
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