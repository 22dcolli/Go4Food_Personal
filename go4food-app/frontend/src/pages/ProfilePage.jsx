/* File contains the Profile page, so everthing to show the user their profile */
import { Link } from 'react-router-dom';

function ProfilePage() {
    return (
        <div>
            <h1>Profile Page</h1>
            <p>This is the profile page.</p>
            <Link to="/home">Go to Home</Link>
        </div>
    );
}

export default ProfilePage;