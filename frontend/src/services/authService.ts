import api from './api';

export interface LoginWithOtpRequest {
  phone_number: string;
}

export interface VerifyOtpRequest {
  phone_number: string;
  code: string;
}

export interface RefreshTokenRequest {
  refresh_token: string;
}

export interface AuthResponse {
  access_token: string;
  refresh_token: string;
  expires_in: number;
  token_type: string;
}

export const authService = {
  sendOtp: async (phoneNumber: string) => {
    const response = await api.post('/auth/otp/send', { phone_number: phoneNumber });
    return response.data;
  },

  verifyOtp: async (data: VerifyOtpRequest) => {
    const response = await api.post<AuthResponse>('/auth/otp/verify', data);
    return response.data;
  },

  refreshToken: async (refreshToken: string) => {
    const response = await api.post<AuthResponse>('/auth/refresh', { refresh_token: refreshToken });
    return response.data;
  },
};