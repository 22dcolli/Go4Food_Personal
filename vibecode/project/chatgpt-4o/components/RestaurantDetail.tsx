import React, { useState } from "react";
import { Restaurant, Review } from "../types";
import ReviewForm from "./ReviewForm";
import PhotoUpload from "./PhotoUpload";

const UPLOAD_PREFIX = (import.meta.env.VITE_API_BASE || "http://localhost:8080").replace(/\/api$/, "");

export default function RestaurantDetail({ restaurant }: { restaurant: Restaurant }) {
  const [reviews, setReviews] = useState<Review[]>(restaurant.reviews);

  function addReview(r: Review) {
    setReviews((prev) => [r, ...prev]);
  }

  return (
    <div className="mt-4 border-t pt-4">
      <div className="grid md:grid-cols-2 gap-4">
        <section>
          <h3 className="font-semibold mb-2">Menu</h3>
          <ul className="space-y-2">
            {restaurant.menu_items.map((m) => (
              <li key={m.id} className="p-2 bg-gray-50 rounded">
                <div className="flex justify-between">
                  <div>
                    <div className="font-medium">{m.name}</div>
                    <div className="text-sm text-gray-600">{m.description}</div>
                    <div className="text-xs mt-1">
                      {m.allergens.map((a) => (
                        <span key={a} className="inline-block mr-2 px-2 py-0.5 text-xs border rounded">{a}</span>
                      ))}
                    </div>
                  </div>
                  <div className="text-sm">{(m.price_cents / 100).toFixed(2)}</div>
                </div>
              </li>
            ))}
          </ul>
        </section>

        <section>
          <h3 className="font-semibold mb-2">Photos</h3>
          <div className="flex gap-2 flex-wrap">
            {restaurant.photos.length === 0 && <div className="text-sm text-gray-500">No photos yet</div>}
            {restaurant.photos.map((p) => (
              <div key={p.id} className="w-28 h-20 bg-gray-100 rounded overflow-hidden">
                <img src={`${UPLOAD_PREFIX}/uploads/${p.filename}`} alt={p.caption || "photo"} className="w-full h-full object-cover" />
              </div>
            ))}
          </div>

          <div className="mt-4">
            <PhotoUpload restaurantId={restaurant.id} />
          </div>
        </section>
      </div>

      <section className="mt-6">
        <h3 className="font-semibold">Reviews</h3>
        <ReviewForm restaurantId={restaurant.id} onCreated={addReview} />
        <div className="mt-4 space-y-3">
          {reviews.length === 0 && <div className="text-sm text-gray-500">No reviews yet</div>}
          {reviews.map((r) => (
            <div key={r.id} className="p-3 bg-white rounded shadow-sm">
              <div className="flex justify-between items-center">
                <div className="text-sm font-medium">{r.author}</div>
                <div className="text-sm">{r.rating} ⭐</div>
              </div>
              <div className="text-xs text-gray-500">{new Date(r.created_at || "").toLocaleString()}</div>
              <div className="mt-2">{r.comment}</div>
            </div>
          ))}
        </div>
      </section>
    </div>
  );
}
