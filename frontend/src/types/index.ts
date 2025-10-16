export interface User {
  id: string;
  name: string;
  email: string;
  created_at: string;
  addresses?: Address[];
}

export interface Address {
  id: string;
  user_id: string;
  city: string;
  country: string;
  created_at: string;
  user?: User;
}

