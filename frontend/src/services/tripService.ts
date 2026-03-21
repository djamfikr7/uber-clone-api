import api from './api';

export interface Trip {
  id: string;
  user_id: string;
  driver_id?: string;
  vehicle_id?: string;
  pickup_address: string;
  pickup_lat: number;
  pickup_lng: number;
  dropoff_address: string;
  dropoff_lat: number;
  dropoff_lng: number;
  vehicle_type: string;
  status: 'requested' | 'confirmed' | 'arrived' | 'started' | 'completed' | 'cancelled';
  estimated_fare: number;
  final_fare: number;
  distance_km: number;
  duration_minutes: number;
  otp: string;
  requested_at: string;
}

export const tripService = {
  createTrip: async (data: {
    user_id: string;
    pickup_address: string;
    pickup_lat: number;
    pickup_lng: number;
    dropoff_address: string;
    dropoff_lat: number;
    dropoff_lng: number;
    vehicle_type: string;
    estimated_fare: number;
  }) => {
    const response = await api.post<Trip>('/trips', data);
    return response.data;
  },

  getTrip: async (tripId: string) => {
    const response = await api.get<Trip>(`/trips/${tripId}`);
    return response.data;
  },

  getUserTrips: async (userId: string) => {
    const response = await api.get<Trip[]>(`/trips/user/${userId}`);
    return response.data;
  },

  confirmTrip: async (tripId: string, data: { driver_id: string; vehicle_id: string }) => {
    const response = await api.post<Trip>(`/trips/${tripId}/confirm`, data);
    return response.data;
  },

  startTrip: async (tripId: string, otp: string) => {
    const response = await api.post<Trip>(`/trips/${tripId}/start`, { otp });
    return response.data;
  },

  completeTrip: async (tripId: string, data: { final_fare: number; distance_km: number; duration_minutes: number }) => {
    const response = await api.post<Trip>(`/trips/${tripId}/complete`, data);
    return response.data;
  },

  cancelTrip: async (tripId: string, reason: string) => {
    const response = await api.post<Trip>(`/trips/${tripId}/cancel`, { reason });
    return response.data;
  },
};