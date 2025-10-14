import React, { useEffect, useState } from "react";
import { Restaurant } from "../types";
import RestaurantCard from "./RestaurantCard";

const API = import.meta.env.VITE_API_BASE || "http://localhost:8080/api";

export default function RestaurantList() {
  const [restaurants, setRestaurants] = useState<Restaurant[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetch(`${API}/restaurants`)
      .then((r) => r.json())
      .then((data) => setRestaurants(data))
      .catch((e) => console.error(e))
      .finally(() => setLoading(false));
  }, []);

  return (
    <div>
      {loading ? (
        <div>Loading...</div>
      ) : (
        <div className="grid gap-6 md:grid-cols-2">
          {restaurants.map((r) => (
            <RestaurantCard key={r.id} restaurant={r} />
          ))}
        </div>
      )}
    </div>
  );
}
