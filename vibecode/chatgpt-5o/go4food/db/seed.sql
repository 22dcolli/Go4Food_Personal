
INSERT IGNORE INTO allergens (name) VALUES
 ('peanuts'), ('tree nuts'), ('dairy'), ('eggs'), ('soy'), ('wheat'), ('fish'), ('shellfish'), ('sesame');

-- sample places
INSERT INTO places (name, lat, lng, categories, price_level, menu, allergens, rating_avg, rating_count) VALUES
('Burger Barn', 41.3113, -105.5911, JSON_ARRAY('American','Burgers'), 1,
 JSON_OBJECT('items', JSON_ARRAY('burger','fries','shakes')),
 JSON_OBJECT('venue_allergens', JSON_ARRAY('wheat','dairy','soy')),
 4.3, 128),
('Casa Verde', 41.3129, -105.5950, JSON_ARRAY('Mexican','Tacos'), 2,
 JSON_OBJECT('items', JSON_ARRAY('tacos','quesadilla','horchata')),
 JSON_OBJECT('venue_allergens', JSON_ARRAY('dairy','wheat','sesame')),
 4.6, 203),
('Sakura Noodles', 41.3138, -105.5833, JSON_ARRAY('Asian','Japanese','Ramen'), 2,
 JSON_OBJECT('items', JSON_ARRAY('ramen','gyoza','matcha')),
 JSON_OBJECT('venue_allergens', JSON_ARRAY('soy','eggs','wheat','sesame')),
 4.5, 96);

-- sample reviews
INSERT INTO reviews (place_id, author, rating, text) VALUES
(1, 'Alex', 5, 'Great burgers and friendly staff'),
(1, 'Sam', 4, 'Loved the shakes; place gets busy'),
(2, 'Rita', 5, 'Best tacos in town; plenty of options'),
(3, 'Lee', 4, 'Savory broth, could be spicier');
