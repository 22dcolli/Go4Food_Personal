import json

# Opens file
with open('go4food_database_small_test.json') as f:
    restaurants = json.load(f)

lines = []

# Goes through each restaurant in file
for r in restaurants:
    # Makes sure it does not include any single quotes that would mess up the SQL syntax
    name = r['name'].replace("'", "\\'")
    address = r['address'].replace("'", "\\'")
    website = r['website_url'].replace("'", "\\'")
    # Adds SQL insert statement, so it can add the data to the database
    lines.append(
        f"INSERT INTO Restaurants (place_id, name, address, latitude, longitude, website_url) "
        f"VALUES ('{r['place_id']}', '{name}', '{address}', {r['latitude']}, {r['longitude']}, '{website}');"
    )
    # Gets the id of the restaurant so we can use it to link the menu items to the restaurant
    lines.append(f"SET @restaurant_id = LAST_INSERT_ID();")

    # Inner loop goes through each menu item for the current restaurant
    for item in r['menu']:
        # Again, ignore any single quotes in the item name and description
        iname = item['item_name'].replace("'", "\\'")
        price = 'NULL' if item['price'] == 'null' else f"'{item['price']}'"
        desc = 'NULL' if item['description'] == 'null' else f"'{item['description'].replace(chr(39), chr(92)+chr(39))}'"
        # Adds SQL insert statement, so it can add to the database
        lines.append(
            f"INSERT INTO Menu_Items (restaurant_id, item_name, price, description) "
            f"VALUES (@restaurant_id, '{iname}', {price}, {desc});"
        )
        # Get the menu item id so we can match it with the allergen and dietary tags
        lines.append(f"SET @item_id = LAST_INSERT_ID();")

        # Inserts as well the allergen and dietary tags for each menu item in correspondence to the selected item
        for allergen in item['allergens']:
            lines.append(f"INSERT INTO Item_Allergens (item_id, allergen_name) VALUES (@item_id, '{allergen}');")
        for tag in item['dietary_tags']:
            lines.append(f"INSERT INTO Item_Dietary_Tags (item_id, tag_name) VALUES (@item_id, '{tag}');")

# Then takes all the SQL statements and puts them in a file to be added to the database
with open('seed_data.sql', 'w') as f:
    f.write('\n'.join(lines))

print("Done! seed_data.sql generated.")
