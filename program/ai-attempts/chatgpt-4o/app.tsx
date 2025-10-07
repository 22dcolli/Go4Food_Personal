import React from "react";
import RestaurantList from "./components/RestaurantList";

export default function App() {
  return (
    <div className="min-h-screen bg-gray-50 text-gray-800">
      <header className="bg-white shadow">
        <div className="max-w-5xl mx-auto px-4 py-6">
          <h1 className="text-2xl font-bold">Food Finder</h1>
        </div>
      </header>
      <main className="max-w-5xl mx-auto px-4 py-8">
        <RestaurantList />
      </main>
    </div>
  );
}
