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

INSERT INTO Restaurants (place_id, name, address, latitude, longitude, website_url) VALUES ('ChIJBeaYN_yRaIcRuf5nW1u7kyQ', 'The Railyard Laramie', '301 Grand Ave, Laramie, WY 82070, USA', 41.3111646, -105.5934015, 'https://www.railyardrestaurants.com/');
SET @restaurant_id = LAST_INSERT_ID();
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Bang Bang Shrimp', NULL, 'Spicy shrimp dish.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Shellfish');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Bison Rigatoni', NULL, 'Hearty rigatoni dish with bison.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'PB&J Bacon Cheeseburger', NULL, 'Bacon cheeseburger with spicy jelly and creamy peanut butter.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Peanut');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Jumbo Wings', NULL, '1 lb of Jumbo Chicken Wings or Chicken Tenders tossed in your choice of sauce or dry rub.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Duck Bacon Wontons', NULL, 'Duck Bacon, charred sweet corn, & cream cheese stuffed wonton wrappers fried crispy and served with pomegranate.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Railyard Chopped Salad', NULL, 'Grilled chicken, tomatoes, red onions, bacon, avocado, and blue cheese crumbles with your choice of dressing.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Mozzarella Logs', NULL, 'Ginormous and amazing appetizer.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Bacon Mac n Cheese Burger', NULL, 'Burger topped with bacon and mac n cheese.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Shrimp Street Tacos', NULL, NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Shellfish');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Fried Brussel Sprouts', NULL, NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Pepperoni Pizza', NULL, 'Very good pizza with pepperoni.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Walleye Tacos', NULL, 'Tacos with walleye fish.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Honey Chicken Sandwich', NULL, 'Spicy chicken sandwich with honey.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Asian Chicken Salad', NULL, NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Fried Egg Burger', NULL, 'Burger topped with a fried egg.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Eggs');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Smoke Stack', NULL, NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Smoked Bison Short Ribs', NULL, NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Dry Aged Ribeye', NULL, NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Fried Raviolis', NULL, NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Eggs');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Chicken Tenders', NULL, NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Sirloin Steak', NULL, NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Restaurants (place_id, name, address, latitude, longitude, website_url) VALUES ('ChIJZ4aEBgCRaIcRtqDIVqJ3veE', 'Hawaiian BBQ House', '305 S 17th St, Laramie, WY 82070, USA', 41.3095886, -105.5746807, 'https://www.hawaiianbbqhousewy.com/');
SET @restaurant_id = LAST_INSERT_ID();
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Teriyaki Chicken Bowl', '$13.99', NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'BBQ Beef Bowl', '$14.99', NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Teriyaki Chicken and BBQ Beef Bowl', '$16.99', NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Veggie Bowl', '$10.99', NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Luau Little Bites', '$9.99', NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Hawaiian BBQ Chicken', '$16.99', 'Grilled all-natural, (NAE) never frozen, boneless and skinless chicken marinated with our special Hawaiian BBQ house sauce.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Teriyaki Chicken', '$17.99', 'Grilled all-natural, (NAE) never frozen, boneless and skinless chicken served with our signature Island Teriyaki Sauce.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Katsu Chicken', '$18.99', 'Japonese style panko breaded crispy tender chicken fillets served with our Katsu dipping sauce.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Eggs');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Hawaiian BBQ Beef', '$20.99', 'Grilled slices of lean and tender Ribeye steak, marinated with a traditional Bulgogi sauce.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Kalbi Short Ribs', '$24.99', 'Juicy tender beef short ribs marinated in our Korean Style BBQ sauce.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Hawaiian BBQ House Mix', '$24.99', 'A blend of our three famous BBQ mixed: BBQ Beef, BBQ Chicken and Kalbi Short Ribs.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Half and Half Plate', '$21.99', 'A popular pairing of two of our most popular items: BBQ beef and BBQ Chicken.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Chicken Combo', '$22.99', 'Best of both words. We served our famous Katsu Chicken and BBQ Chicken together for out Chicken lovers.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Eggs');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Beef Combo', '$23.99', 'A meat lover�s favorite: Kalbi Short Ribs and BBQ Beef.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Garden Plate', '$12.99', 'Vegans Dream! All green and no meat. Double veggies and double fresh salad.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegan');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Steamed White Rice', '$2.99', NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegan');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Gluten-Free');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Macaroni Salad', '$3.99', NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Eggs');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Yaki-Soba Noodles', '$8.00', NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Side Salad', '$3.99', NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegan');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Gluten-Free');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Mixed Vegetables', '$4.99', NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegan');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Gluten-Free');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Seasonal Fresh Fruit', '$5.00', NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegan');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Gluten-Free');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Half- Avocado', '$2.50', NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegan');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Gluten-Free');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Grilled Pineapple', '$1.00', NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegan');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Gluten-Free');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Restaurants (place_id, name, address, latitude, longitude, website_url) VALUES ('ChIJV-425eGPaIcRzm_lTUmLMDI', 'Altitude Chophouse & Brewery', '320 S 2nd St, Laramie, WY 82070, USA', 41.3103531, -105.5953695, 'http://www.altitudechophouse.com/');
SET @restaurant_id = LAST_INSERT_ID();
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Chicken Piccata', NULL, NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Cedar Plank Salmon', NULL, NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Center Cut Ribeye', NULL, NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'signature burgers', NULL, NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Restaurants (place_id, name, address, latitude, longitude, website_url) VALUES ('ChIJF4fPEeKPaIcRq5gWKnVlrlg', 'Born In A Barn', '100 E Ivinson Ave, Laramie, WY 82070, USA', 41.3119868, -105.5959334, 'http://borninabarn307.com/');
SET @restaurant_id = LAST_INSERT_ID();
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Barnchos', NULL, 'World famous dish approved by Diners, Drive-Ins and Dives.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Popper burger', NULL, 'A burger approved by Diners, Drive-Ins and Dives, and highly praised by customers.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'naughty burger', NULL, 'A delicious burger; lettuce, tomatoes, onions and pickles are served on request.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'traditional wings', NULL, NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'smoked wings', NULL, NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Restaurants (place_id, name, address, latitude, longitude, website_url) VALUES ('ChIJRd4RROeRaIcRapDCER21pus', 'MrBeast Burger', '204 S 30th St, Laramie, WY 82070, USA', 41.3103163, -105.5583829, 'https://www.mrbeastburger.com/?utm_source=Yext&utm_medium=Yext&utm_campaign=1051112187');
SET @restaurant_id = LAST_INSERT_ID();
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Beast Style Burger Combo', NULL, 'Smashed crispy beef patties with house seasoning, American cheese, pickles, diced onion, mayo, ketchup, and brown mustard on a toasted bun served with your choice of fries and a drink.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Eggs');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Chicken Sandwich Combo', NULL, 'A Crispy Chicken Tender Sandwich or Nashville Hot Chicken Tender Sandwich with your choice of Crinkle Fries or Beast Style fries and a drink.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Eggs');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Beast Style', NULL, 'Smashed crispy beef patties with house seasoning, American cheese, pickles, diced onion, mayo, ketchup, and brown mustard on a toasted bun.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Eggs');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Chandler Style', NULL, 'Two smashed crispy beef patties with house seasoning, served plain with American cheese on a toasted bun.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Karl�s Deluxe', NULL, 'A patty melt served Karl�s Style with a crispy seasoned beef patty, caramelized onions and cheese on a toasted inverted bun.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Impossible� Beast Style Combo', NULL, 'Smashed crispy Impossible� patties with house seasoning, American cheese, pickles, diced onion, mayo, ketchup, and brown mustard on a toasted bun served with your choice of fries and a drink.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Eggs');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Impossible� Beast Style', NULL, 'Smashed crispy Impossible� patties with house seasoning, American cheese, pickles, diced onion, mayo, ketchup, and brown mustard on a toasted bun.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Eggs');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Impossible� Chandler Style', NULL, 'Two smashed crispy Impossible� patties with house seasoning, served plain with American cheese on a toasted bun.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Impossible� Karl�s Deluxe', NULL, 'A patty melt served Karl�s Style with a crispy seasoned Impossible� patty, caramelized onions and cheese on a toasted inverted bun.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Karl�s Grilled Cheese', NULL, '3 slices of American cheese griddled crisp on an inverted bun');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Crispy Chicken Tender Sandwich', NULL, 'with mayo, shredded lettuce and pickles on a toasted bun.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Eggs');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Nashville Hot Chicken Tender Sandwich', NULL, 'with mayo, ketchup, shredded lettuce and pickles on a toasted bun.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Eggs');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Crinkle Fries', NULL, 'Crinkle fries lightly seasoned with salt.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegan');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Gluten-Free');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Signature Crinkle Fries', NULL, 'Crinkle fries seasoned with spicy red pepper, garlic, paprika, sugar, and a hint of lime.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegan');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Gluten-Free');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Beast Style Fries', NULL, 'Seasoned crinkle fries loaded with caramelized onions, American cheese, pickles, mayo, ketchup and mustard.');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Eggs');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Chocolate Chip Cookie', NULL, 'Freshly baked chocolate chip cookie');
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Dairy');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Gluten');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Eggs');
INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, 'Soy');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Canned Pepsi', NULL, NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegan');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Gluten-Free');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Canned Diet Pepsi', NULL, NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegan');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Gluten-Free');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Canned Starry', NULL, NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegan');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Gluten-Free');
INSERT INTO Menu_Items (restaurant_id, item_name, price, description) VALUES (@restaurant_id, 'Aquafina Bottled Water', NULL, NULL);
SET @item_id = LAST_INSERT_ID();
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegan');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Vegetarian');
INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, 'Gluten-Free');