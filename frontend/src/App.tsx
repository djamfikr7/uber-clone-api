import React from 'react';
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { LoginPage } from './pages/LoginPage';
import { VerifyOtpPage } from './pages/VerifyOtpPage';
import { DashboardPage } from './pages/DashboardPage';
import { DriverRegistrationPage } from './pages/DriverRegistrationPage';
import { DriverDashboardPage } from './pages/DriverDashboardPage';
import { colors } from './utils/theme';

const App: React.FC = () => {
  const isAuthenticated = !!localStorage.getItem('access_token');

  return (
    <BrowserRouter>
      <div style={{ minHeight: '100vh', background: colors.background }}>
        <Routes>
          <Route path="/login" element={<LoginPage />} />
          <Route path="/verify-otp" element={<VerifyOtpPage />} />
          <Route path="/dashboard" element={isAuthenticated ? <DashboardPage /> : <Navigate to="/login" />} />
          <Route path="/driver/register" element={<DriverRegistrationPage />} />
          <Route path="/driver/dashboard" element={<DriverDashboardPage />} />
          <Route path="/" element={<Navigate to={isAuthenticated ? '/dashboard' : '/login'} />} />
        </Routes>
      </div>
    </BrowserRouter>
  );
};

export default App;