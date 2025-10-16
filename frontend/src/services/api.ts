import { User, Address } from '../types';

const API_BASE_URL = 'http://localhost:8099';

export const api = {
  async getUsers(): Promise<User[]> {
    const response = await fetch(`${API_BASE_URL}/users`);
    if (!response.ok) {
      throw new Error('Failed to fetch users');
    }
    return response.json();
  },

  async getUser(id: string): Promise<User> {
    const response = await fetch(`${API_BASE_URL}/users/${id}`);
    if (!response.ok) {
      throw new Error('Failed to fetch user');
    }
    return response.json();
  },

  async getAddresses(): Promise<Address[]> {
    const response = await fetch(`${API_BASE_URL}/addresses`);
    if (!response.ok) {
      throw new Error('Failed to fetch addresses');
    }
    return response.json();
  },
};

