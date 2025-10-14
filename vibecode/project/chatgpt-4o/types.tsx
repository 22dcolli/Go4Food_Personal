export type StringSlice = string[];

export interface MenuItem {
  id: number;
  restaurant_id?: number;
  name: string;
  description?: string;
  price_cents: number;
  allergens: StringSlice;
}

export interface Review {
  id: number;
  restaurant_id?: number;
  author: string;
  rating: number;
  comment?: string;
  created_at?: string;
}

export interface Photo {
  id: number;
  restaurant_id?: number;
  filename: string;
  caption?: string;
  created_at?: string;
}

export interface Restaurant {
  id: number;
  name: string;
  address?: string;
  menu_items: MenuItem[];
  reviews: Review[];
  photos: Photo[];
  created_at?: string;
}
