const API_BASE_URL = 'http://localhost:8080';


// Function to send user parameters (food, distance, price) to the backend
export const userParameters = async (food, distance, price) => {
    // Create a URLSearchParams object so the food, distance, price passes as a query parameter
    const parameters = new URLSearchParams({ item: food, distance, price });
    const response = await fetch(`${API_BASE_URL}/api/v1/food?${parameters}`);

    // If the response was not received successfully, throw an error
    if (!response.ok) {
        throw new Error('Failed to submit user parameters');
    }

    // If the response was successful, return the response as JSON
    return response.json();

};