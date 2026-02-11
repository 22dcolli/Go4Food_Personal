const API_BASE_URL = 'http://localhost:8080';


// Function to submit a food item and send it to the backend
export const submitFoodItem = async (foodItem) => {
    // Create the response and send it to the backend using the HTTP verb POST and the endpoint /api/food
    const response = await fetch(`${API_BASE_URL}/api/food`, {
        method: 'POST',
        headers: {   'Content-Type': 'application/json' },
        body: JSON.stringify({ item: foodItem })
    });

    // If the reponse was not received successfully, throw an error
    if (!response.ok) {
        throw new Error('Failed to submit food item');
    }

    // If the response was successful, return the response as JSON
    return response.json();

};

export const submitFilters = async (distance, price) => {
    const response = await fetch(`${API_BASE_URL}/api/filters`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ distance, price })
    });

    if(!response.ok) {
        throw new Error('Failed to submit selected filters');
    }

    return response.json();
}