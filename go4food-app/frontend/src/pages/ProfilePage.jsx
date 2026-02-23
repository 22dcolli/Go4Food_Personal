/* File contains the Profile page, so everthing to show the user their profile */
import { Link } from 'react-router-dom';
import './ProfilePage.css';
import { useState } from 'react';


function ProfilePage() {
    const [filters, setFilters] = useState({});

    const handleChange = (e) => {
        const { name, checked } = e.target;
        setFilters((prev) => ({...prev, [name]: checked}));
    };

    const selectedItems = Object.keys(filters).filter(
        (key) => filters[key]
    );

    return (
        <div className ="profilePage">
            <h1>Profile Page</h1>
            <Link to="/home">Go to Home</Link>
            <div className ="checkbox-section">
                <div className ="checkbox-container">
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