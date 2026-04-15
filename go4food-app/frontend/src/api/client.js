const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

// Function to get the user's stored allergens from backend using the user ID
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

// Function to send user parameters (food, distance, price, optional location) to the backend
export const userParameters = async (food, distance, price, lat = null, lon = null, allergens = []) => {
  const parameters = new URLSearchParams();

  parameters.append('item', food);

  if (distance !== undefined && distance !== null && distance !== '') {
    parameters.append('distance', distance);
  }

  if (price !== undefined && price !== null && price !== '') {
    parameters.append('price', price);
  }

  if (lat !== undefined && lat !== null) {
    parameters.append('lat', lat);
  }

  if (lon !== undefined && lon !== null) {
    parameters.append('lon', lon);
  }

  // Get the token from session storage
  const token = sessionStorage.getItem('token');
  // Assign to the allergens passed in from the home/results page if any
  let updatedAllergens = allergens;

  // If there are no allergens from the filters tab on the home/results page,
  // choose the allergens saved on the user's profile if they are logged in
  if(updatedAllergens.length === 0) {
    // If there is a token, decode
    if (token) {
      const payload = JSON.parse(atob(token.split('.')[1]));
      // Get the allergen information from the payload
      const allergenData = await getUserAllergens(payload.user_id);
      // Allergens either has data or is an empty array
      updatedAllergens = allergenData || [];
    }
  }


  // For each allergen, add it to the parameters as a separate allergen parameter
  updatedAllergens.forEach((allergen) => parameters.append('allergens', allergen.allergen_name));

  const response = await fetch(`${API_BASE_URL}/api/v1/food?${parameters.toString()}`);

  if (!response.ok) {
    const errorBody = await response.json().catch(() => ({}));
    throw new Error(errorBody.error || 'Failed to submit user parameters');
  }

  return response.json();
};

// Function used by the results/map page
export const searchFood = async ({ item, distance, price, lat, lon, allergens = [] }) => {
  return userParameters(item, distance, price, lat, lon, allergens);
};

// Function to send user credentials for authentication in the backend
export const userCredentials = async (username, password) => {
  const response = await fetch(`${API_BASE_URL}/api/v1/login`, {
    // Backend login currently expects email in this field.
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
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    // Use backend field names here so account creation works correctly.
    body: JSON.stringify({
      email,
      password,
      first_name: firstName,
      last_name: lastName,
    }),
  });

  if (!response.ok) {
    throw new Error('Failed to create user');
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