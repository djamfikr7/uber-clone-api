import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { NeoButton, NeoInput, NeoCard } from '../components/common';
import { authService } from '../services/authService';
import { colors, typography, spacing } from '../utils/theme';
import { PhoneIcon } from '../assets/icons';

export const DriverRegistrationPage: React.FC = () => {
  const navigate = useNavigate();
  const [formData, setFormData] = useState({
    phoneNumber: '',
    email: '',
    fullName: '',
    licenseNumber: '',
  });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const handleSendOtp = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);

    try {
      await authService.sendOtp(formData.phoneNumber);
      window.sessionStorage.setItem('driver_registration', JSON.stringify(formData));
      navigate('/driver/verify-otp');
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to send OTP');
    } finally {
      setLoading(false);
    }
  };

  const containerStyle: React.CSSProperties = {
    display: 'flex',
    justifyContent: 'center',
    alignItems: 'center',
    minHeight: '100vh',
    background: colors.background,
    padding: spacing.lg,
  };

  const cardStyle: React.CSSProperties = {
    width: '100%',
    maxWidth: '450px',
  };

  const titleStyle: React.CSSProperties = {
    fontFamily: typography.fontFamily,
    fontSize: typography.sizes.xxl,
    fontWeight: typography.weights.bold,
    color: colors.textDark,
    textAlign: 'center',
    marginBottom: spacing.sm,
  };

  const subtitleStyle: React.CSSProperties = {
    fontFamily: typography.fontFamily,
    fontSize: typography.sizes.md,
    color: colors.textLight,
    textAlign: 'center',
    marginBottom: spacing.xl,
  };

  const formStyle: React.CSSProperties = {
    display: 'flex',
    flexDirection: 'column',
    gap: spacing.md,
  };

  return (
    <div style={containerStyle}>
      <NeoCard style={cardStyle}>
        <h1 style={titleStyle}>Become a Driver</h1>
        <p style={subtitleStyle}>Enter your details to start driving</p>

        <form style={formStyle} onSubmit={handleSendOtp}>
          <NeoInput
            type="tel"
            label="Phone Number"
            placeholder="+1 234 567 8900"
            value={formData.phoneNumber}
            onChange={(e: any) => setFormData({ ...formData, phoneNumber: e.target.value })}
            icon={<PhoneIcon />}
            fullWidth
            required
          />

          <NeoInput
            type="email"
            label="Email"
            placeholder="driver@email.com"
            value={formData.email}
            onChange={(e: any) => setFormData({ ...formData, email: e.target.value })}
            fullWidth
            required
          />

          <NeoInput
            type="text"
            label="Full Name"
            placeholder="John Doe"
            value={formData.fullName}
            onChange={(e: any) => setFormData({ ...formData, fullName: e.target.value })}
            fullWidth
            required
          />

          <NeoInput
            type="text"
            label="License Number"
            placeholder="DL-12345678"
            value={formData.licenseNumber}
            onChange={(e: any) => setFormData({ ...formData, licenseNumber: e.target.value })}
            fullWidth
            required
          />

          {error && (
            <p style={{ color: colors.error, fontSize: typography.sizes.sm, margin: 0 }}>
              {error}
            </p>
          )}

          <NeoButton type="submit" fullWidth loading={loading}>
            Continue
          </NeoButton>

          <NeoButton
            type="button"
            variant="flat"
            fullWidth
            onClick={() => navigate('/login')}
          >
            Back to User Login
          </NeoButton>
        </form>
      </NeoCard>
    </div>
  );
};