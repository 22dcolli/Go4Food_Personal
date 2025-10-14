import React, { useState } from "react";
import { Restaurant, Review, Photo } from "../types";
import RestaurantDetail from "./RestaurantDetail";

const API_UPLOAD = import.meta.env.VITE_API_BASE || "http://localhost:8080/api";
const UPLOAD_PREFIX = (import.meta.env.VITE_API_BASE || "http://localhost:8080").replace(/\/api$/, "");

export default function RestaurantCard({ restaurant }: { restaurant: Restaurant }) {
  const [open, setOpen] = useState(false);

  const avgRating = restaurant.reviews.length
    ? (restaurant.reviews.reduce((s, r) => s + r.rating, 0) / restaurant.reviews.length).toFixed(1)
    : "—";

  const thumbnail = restaurant.photos[0]
    ? `${UPLOAD_PREFIX}/uploads/${restaurant.photos[0].filename}`
    : undefined;

  return (
    <div className="bg-white rounded-lg shadow p-4">
      <div className="flex">
        <div className="w-24 h-24 bg-gray-100 rounded overflow-hidden flex-shrink-0">
          {thumbnail ? (
            // eslint-disable-next-line jsx-a11y/img-redundant-alt
            <img src={thumbnail} alt="restaurant photo" className="w-full h-full object-cover" />
          ) : (
            <div className="w-full h-full flex items-center justify-center text-sm text-gray-400">No photo</div>
          )}
        </div>
        <div className="ml-4 flex-1">
          <h2 className="font-semibold">{restaurant.name}</h2>
          <div className="text-sm text-gray-500">{restaurant.address}</div>
          <div className="mt-2 text-sm">Avg rating: {avgRating} ({restaurant.reviews.length})</div>
        </div>
        <div className="ml-4">
          <button
            className="bg-blue-600 text-white px-3 py-2 rounded"
            onClick={() => setOpen((s) => !s)}
          >
            {open ? "Close" : "View"}
          </button>
        </div>
      </div>

      {open && <RestaurantDetail restaurant={restaurant} />}
    </div>
  );
}
