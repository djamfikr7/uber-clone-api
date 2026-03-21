import api from './api';

export interface UserProfile {
  id: string;
  phone_number: string;
  email: string;
  full_name: string;
  profile_picture_url?: string;
  preferred_language: string;
  preferred_currency: string;
  notification_enabled: boolean;
  marketing_consent: boolean;
  status: string;
  email_verified: boolean;
  phone_verified: boolean;
  created_at: string;
}

export interface UpdateProfileRequest {
  full_name?: string;
  email?: string;
  preferred_language?: string;
  preferred_currency?: string;
  notification_enabled?: boolean;
  marketing_consent?: boolean;
  profile_picture_url?: string;
}

export interface Address {
  id: string;
  user_id: string;
  label: string;
  street: string;
  city: string;
  state: string;
  postal_code: string;
  country: string;
  latitude: number;
  longitude: number;
  is_default: boolean;
  created_at: string;
  updated_at: string;
}

export const userService = {
  getProfile: async (userId: string) => {
    const response = await api.get<UserProfile>(`/users/${userId}`);
    return response.data;
  },

  updateProfile: async (userId: string, data: UpdateProfileRequest) => {
    const response = await api.put<UserProfile>(`/users/${userId}`, data);
    return response.data;
  },

  deleteAccount: async (userId: string) => {
    const response = await api.delete(`/users/${userId}`);
    return response.data;
  },

  getAddresses: async (userId: string) => {
    const response = await api.get<Address[]>(`/users/${userId}/addresses`);
    return response.data;
  },

  createAddress: async (userId: string, data: Partial<Address>) => {
    const response = await api.post<Address>(`/users/${userId}/addresses`, data);
    return response.data;
  },

  updateAddress: async (userId: string, addressId: string, data: Partial<Address>) => {
    const response = await api.put<Address>(`/users/${userId}/addresses/${addressId}`, data);
    return response.data;
  },

  deleteAddress: async (userId: string, addressId: string) => {
    const response = await api.delete(`/users/${userId}/addresses/${addressId}`);
    return response.data;
  },

  setDefaultAddress: async (userId: string, addressId: string) => {
    const response = await api.put(`/users/${userId}/addresses/${addressId}/default`);
    return response.data;
  },
};