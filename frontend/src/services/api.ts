import axios, { AxiosError, AxiosRequestConfig } from 'axios';

const api = axios.create({
  baseURL: '/api',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
});

api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('uber_auth_token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

api.interceptors.response.use(
  (response) => response,
  async (error: AxiosError) => {
    const originalRequest = error.config;

    if (error.response?.status === 401 && originalRequest) {
      localStorage.removeItem('uber_auth_token');
      localStorage.removeItem('uber_refresh_token');
      window.location.href = '/login';
    }

    return Promise.reject(error);
  }
);

export interface ApiResponse<T> {
  data: T;
  message?: string;
  success: boolean;
}

export const apiService = {
  get<T>(url: string, config?: AxiosRequestConfig): Promise<T> {
    return api.get<ApiResponse<T>>(url, config).then((response) => response.data.data);
  },

  post<T>(url: string, data?: unknown, config?: AxiosRequestConfig): Promise<T> {
    return api.post<ApiResponse<T>>(url, data, config).then((response) => response.data.data);
  },

  put<T>(url: string, data?: unknown, config?: AxiosRequestConfig): Promise<T> {
    return api.put<ApiResponse<T>>(url, data, config).then((response) => response.data.data);
  },

  patch<T>(url: string, data?: unknown, config?: AxiosRequestConfig): Promise<T> {
    return api.patch<ApiResponse<T>>(url, data, config).then((response) => response.data.data);
  },

  delete<T>(url: string, config?: AxiosRequestConfig): Promise<T> {
    return api.delete<ApiResponse<T>>(url, config).then((response) => response.data.data);
  },
};

export default api;
