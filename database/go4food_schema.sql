-- Create the Database
CREATE DATABASE IF NOT EXISTS go4food_db;
USE go4food_db;

-- ==========================================
-- PART 1: USER DATA
-- ==========================================

CREATE TABLE Users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    last_known_lat DECIMAL(10, 8),  -- For distance calculation
    last_known_lon DECIMAL(11, 8),  -- For distance calculation
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE User_Allergies (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT,
    allergen_name VARCHAR(100) NOT NULL, -- e.g., 'Peanut', 'Dairy'
    FOREIGN KEY (user_id) REFERENCES Users(id) ON DELETE CASCADE
);

-- ==========================================
-- PART 2: RESTAURANT & MENU DATA
-- ==========================================

CREATE TABLE Restaurants (
    id INT AUTO_INCREMENT PRIMARY KEY,
    place_id VARCHAR(255) UNIQUE NOT NULL, -- The Google ID
    name VARCHAR(255) NOT NULL,
    address VARCHAR(512),
    latitude DECIMAL(10, 8) NOT NULL,  -- Required for the Haversine formula
    longitude DECIMAL(11, 8) NOT NULL, -- Required for the Haversine formula
    website_url VARCHAR(512),
    last_scraped_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE Menu_Items (
    id INT AUTO_INCREMENT PRIMARY KEY,
    restaurant_id INT,
    item_name VARCHAR(255) NOT NULL,
    price VARCHAR(50), -- VARCHAR because it might say "Market Price" or "$15.99"
    description TEXT,  -- Optional: In case Gemini pulls dish descriptions
    FOREIGN KEY (restaurant_id) REFERENCES Restaurants(id) ON DELETE CASCADE
);

CREATE TABLE Item_Allergens (
    id INT AUTO_INCREMENT PRIMARY KEY,
    item_id INT,
    allergen_name VARCHAR(100) NOT NULL, -- e.g., 'Peanut', 'Gluten'
    FOREIGN KEY (item_id) REFERENCES Menu_Items(id) ON DELETE CASCADE
);

CREATE TABLE Item_Dietary_Tags (
    id INT AUTO_INCREMENT PRIMARY KEY,
    item_id INT,
    tag_name VARCHAR(100) NOT NULL, -- e.g., 'Vegan', 'Halal'
    FOREIGN KEY (item_id) REFERENCES Menu_Items(id) ON DELETE CASCADE
);
