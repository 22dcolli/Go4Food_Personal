const API_BASE_URL = 'http://localhost:8080';


// Function to send user parameters (food, distance, price) to the backend
export const userParameters = async (food, distance, price) => {
    const token = sessionStorage.getItem("token");
    let allergens = [];
    // If there is a token, get the user id and then retrieve the user's allergens
    // Token means user is logged in
    // If user not logged in, allergens will just be passes as an empty array
    // FUTURE: May need to change this if we had allergen selection for not logged in users
    if (token) {
        const payload = JSON.parse(atob(token.split('.')[1]));
        const allergenData = await getUserAllergens(payload.user_id);
        // Add any allergens to the array, if none, array is empty
        allergens = allergenData.allergens || [];
    }
    // Create a URLSearchParams object so the food, distance, price, and allergens passes as a query parameter
    const parameters = new URLSearchParams({ item: food, distance, price, allergens });
    const response = await fetch(`${API_BASE_URL}/api/v1/food?${parameters}`);

    // If the response was not received successfully, throw an error
    if (!response.ok) {
        throw new Error('Failed to submit user parameters');
    }

    // If the response was successful, return the response as JSON
    return response.json();

};

// Function to send user credentials for authentication in the backend
export const userCredentials = async (username, password) => {
    const response = await fetch(`${API_BASE_URL}/api/v1/login`, {
        // Giving the response the HTTP verb, content type, and using the JSON model to send the username and password
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify({ email: username, password }),
    });

    if (!response.ok) {
        throw new Error('Failed to submit user credentials');
    }   

    return response.json();
};

// Function to send user credentials for creating the user
export const createUser = async (email, password, firstName, lastName) => {
    const response = await fetch(`${API_BASE_URL}/api/v1/users`, {
        // Giving the response the HTTP verb, content type, and using the JSON model to send the email, password, first name, and last name
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify({ email, password, firstName, lastName }),
    });

    if (!response.ok) {
        throw new Error('Failed to create user');
    }

    return response.json();
};

export const getUserAllergens = async (userId) => {
    // Send a GET to get the user's allergens by user ID and return JSON response
    const response = await fetch(`${API_BASE_URL}/api/v1/users/${userId}/allergens`, {
        method: 'GET',
    });

    if (!response.ok) {
        throw new Error('Failed to fetch user allergens');
    }

    return response.json();
};

export const updateUserAllergens = async (userId, allergens) => {
    // Send a PUT to update the user's allergens by user ID and return JSON response
    const response = await fetch(`${API_BASE_URL}/api/v1/users/${userId}/allergens`, {
        method: 'PUT',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(allergens),
    });

    if (!response.ok) {
        throw new Error('Failed to update user allergens');
    }

    return response.json();
};


