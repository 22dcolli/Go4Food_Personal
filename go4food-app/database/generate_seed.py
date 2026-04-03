import json
from pathlib import Path


BASE_DIR = Path(__file__).resolve().parent
INPUT_PATH = BASE_DIR / "after_agent_menu_v8.json"
OUTPUT_PATH = BASE_DIR / "seed_data.sql"


def sql_escape(value: str) -> str:
    return value.replace("\\", "\\\\").replace("'", "\\'")


def sql_literal(value) -> str:
    if value is None:
        return "NULL"
    if not isinstance(value, str):
        value = str(value)
    return f"'{sql_escape(value)}'"


def main() -> None:
    with INPUT_PATH.open(encoding="utf-8") as f:
        restaurants = json.load(f)

    lines = []
    restaurant_count = 0
    menu_item_count = 0

    for restaurant in restaurants:
        restaurant_count += 1
        lines.append(
            "INSERT INTO Restaurants (place_id, name, address, latitude, longitude, website_url) "
            f"VALUES ({sql_literal(restaurant['place_id'])}, "
            f"{sql_literal(restaurant['name'])}, "
            f"{sql_literal(restaurant.get('address'))}, "
            f"{restaurant['latitude']}, "
            f"{restaurant['longitude']}, "
            f"{sql_literal(restaurant.get('website_url'))});"
        )
        lines.append("SET @restaurant_id = LAST_INSERT_ID();")

        for item in restaurant.get("menu", []):
            menu_item_count += 1
            lines.append(
                "INSERT INTO Menu_Items (restaurant_id, item_name, price, description) "
                f"VALUES (@restaurant_id, "
                f"{sql_literal(item['item_name'])}, "
                f"{sql_literal(item.get('price'))}, "
                f"{sql_literal(item.get('description'))});"
            )
            lines.append("SET @item_id = LAST_INSERT_ID();")

            for allergen in item.get("allergens", []):
                lines.append(
                    "INSERT INTO Item_Allergens (item_id, allergen_name) "
                    f"VALUES (@item_id, {sql_literal(allergen)});"
                )

            for tag in item.get("dietary_tags", []):
                lines.append(
                    "INSERT INTO Item_Dietary_Tags (item_id, tag_name) "
                    f"VALUES (@item_id, {sql_literal(tag)});"
                )

    OUTPUT_PATH.write_text("\n".join(lines), encoding="utf-8")
    print(
        f"Done! Generated {OUTPUT_PATH.name} from {INPUT_PATH.name} "
        f"with {restaurant_count} restaurants and {menu_item_count} menu items."
    )


if __name__ == "__main__":
    main()
