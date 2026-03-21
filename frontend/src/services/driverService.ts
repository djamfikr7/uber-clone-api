import api from './api';

export interface Driver {
  id: string;
  user_id: string;
  email: string;
  full_name: string;
  phone_number: string;
  license_number: string;
  rating: number;
  total_rides: number;
  acceptance_rate: number;
  status: string;
}

export interface NearbyDriver {
  driver_id: string;
  latitude: number;
  longitude: number;
  distance: number;
  vehicle_type: string;
  rating: number;
}

export const driverService = {
  registerDriver: async (data: {
    user_id: string;
    email: string;
    full_name: string;
    phone_number: string;
    license_number: string;
  }) => {
    const response = await api.post<Driver>('/drivers', data);
    return response.data;
  },

  getDriver: async (driverId: string) => {
    const response = await api.get<Driver>(`/drivers/${driverId}`);
    return response.data;
  },

  getNearbyDrivers: async (params: {
    latitude: number;
    longitude: number;
    radius_km?: number;
    vehicle_type?: string;
  }) => {
    const response = await api.get<NearbyDriver[]>('/drivers/nearby', { params });
    return response.data;
  },

  goOnline: async (driverId: string, data: { latitude: number; longitude: number }) => {
    const response = await api.post(`/drivers/${driverId}/online`, data);
    return response.data;
  },

  goOffline: async (driverId: string) => {
    const response = await api.post(`/drivers/${driverId}/offline`);
    return response.data;
  },

  updateLocation: async (driverId: string, data: { latitude: number; longitude: number; heading?: number; speed?: number }) => {
    const response = await api.put(`/drivers/${driverId}/location`, data);
    return response.data;
  },

  addVehicle: async (driverId: string, data: {
    make: string;
    model: string;
    year: number;
    license_plate: string;
    color: string;
    type: string;
    capacity: number;
    is_primary: boolean;
  }) => {
    const response = await api.post(`/drivers/${driverId}/vehicles`, data);
    return response.data;
  },

  getDriverVehicles: async (driverId: string) => {
    const response = await api.get(`/drivers/${driverId}/vehicles`);
    return response.data;
  },
};