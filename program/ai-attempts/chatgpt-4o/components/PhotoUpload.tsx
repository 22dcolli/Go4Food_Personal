import React, { useState } from "react";

const API = import.meta.env.VITE_API_BASE || "http://localhost:8080/api";
const UPLOAD_PREFIX = (import.meta.env.VITE_API_BASE || "http://localhost:8080").replace(/\/api$/, "");

export default function PhotoUpload({ restaurantId }: { restaurantId: number }) {
  const [file, setFile] = useState<File | null>(null);
  const [caption, setCaption] = useState("");
  const [loading, setLoading] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    if (!file) return alert("Pick a photo");
    setLoading(true);
    const fd = new FormData();
    fd.append("photo", file);
    fd.append("caption", caption || "");
    try {
      const res = await fetch(`${API}/restaurants/${restaurantId}/photos`, {
        method: "POST",
        body: fd,
      });
      if (!res.ok) throw new Error("upload failed");
      const data = await res.json();
      alert("Uploaded!");
      setFile(null);
      setCaption("");
      // Optional: you could trigger a refresh of details to show the photo
    } catch (err) {
      console.error(err);
      alert("Upload failed");
    } finally {
      setLoading(false);
    }
  }

  return (
    <form onSubmit={submit} className="mt-3 grid gap-2">
      <input type="file" accept="image/*" onChange={(e) => setFile(e.target.files?.[0] ?? null)} />
      <input placeholder="Caption (optional)" value={caption} onChange={(e) => setCaption(e.target.value)} className="p-2 border rounded" />
      <div>
        <button disabled={loading} className="bg-blue-600 text-white px-3 py-2 rounded">
          {loading ? "Uploading..." : "Upload Photo"}
        </button>
      </div>
    </form>
  );
}
