import React, { useState } from "react";
import { Review } from "../types";

const API = import.meta.env.VITE_API_BASE || "http://localhost:8080/api";

export default function ReviewForm({ restaurantId, onCreated }: { restaurantId: number; onCreated: (r: Review) => void }) {
  const [author, setAuthor] = useState("");
  const [rating, setRating] = useState(5);
  const [comment, setComment] = useState("");
  const [loading, setLoading] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setLoading(true);
    try {
      const res = await fetch(`${API}/restaurants/${restaurantId}/reviews`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ author, rating, comment }),
      });
      if (!res.ok) throw new Error("failed");
      const data = await res.json();
      onCreated(data);
      setAuthor("");
      setRating(5);
      setComment("");
    } catch (err) {
      console.error(err);
      alert("Could not submit review");
    } finally {
      setLoading(false);
    }
  }

  return (
    <form onSubmit={submit} className="mt-3 grid gap-2 md:grid-cols-4">
      <input placeholder="Your name" required value={author} onChange={(e) => setAuthor(e.target.value)} className="col-span-1 p-2 border rounded" />
      <select value={rating} onChange={(e) => setRating(Number(e.target.value))} className="col-span-1 p-2 border rounded">
        {[5,4,3,2,1].map((v) => <option key={v} value={v}>{v} ⭐</option>)}
      </select>
      <input placeholder="Comment" value={comment} onChange={(e) => setComment(e.target.value)} className="col-span-2 p-2 border rounded" />
      <div className="col-span-4">
        <button disabled={loading} type="submit" className="mt-2 bg-green-600 text-white px-3 py-2 rounded">
          {loading ? "Posting..." : "Post review"}
        </button>
      </div>
    </form>
  );
}
