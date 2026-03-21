import api from './api';

export interface FareEstimate {
  vehicle_type: string;
  estimated_distance_km: number;
  estimated_duration_minutes: number;
  base_fare: number;
  distance_fare: number;
  time_fare: number;
  booking_fee: number;
  surge_multiplier: number;
  estimated_total: number;
}

export const pricingService = {
  calculateFare: async (data: {
    vehicle_type: string;
    distance_km: number;
    duration_minutes: number;
    surge_multiplier?: number;
  }) => {
    const response = await api.post<FareEstimate>('/pricing/calculate', data);
    return response.data;
  },

  getEstimate: async (data: {
    vehicle_type: string;
    pickup_lat: number;
    pickup_lng: number;
    dropoff_lat: number;
    dropoff_lng: number;
  }) => {
    const response = await api.post<FareEstimate>('/pricing/estimate', data);
    return response.data;
  },

  getSurgeMultiplier: async (zoneId: string) => {
    const response = await api.get<{ zone_id: string; multiplier: number }>('/pricing/surge', {
      params: { zone_id: zoneId },
    });
    return response.data;
  },
};