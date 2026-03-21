import React, { useState } from 'react';
import { useNavigate, useLocation } from 'react-router-dom';
import { NeoButton, NeoInput, NeoCard } from '../components/common';
import { authService } from '../services/authService';
import { colors, typography, spacing } from '../utils/theme';

export const VerifyOtpPage: React.FC = () => {
  const navigate = useNavigate();
  const location = useLocation();
  const phoneNumber = (location.state as any)?.phoneNumber || '';

  const [otp, setOtp] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const handleVerify = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);

    try {
      const response = await authService.verifyOtp({ phone_number: phoneNumber, code: otp });
      localStorage.setItem('access_token', response.access_token);
      localStorage.setItem('refresh_token', response.refresh_token);
      navigate('/dashboard');
    } catch (err: any) {
      setError(err.response?.data?.error || 'Invalid OTP. Please try again.');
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
    maxWidth: '400px',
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
    gap: spacing.lg,
  };

  const resendStyle: React.CSSProperties = {
    fontFamily: typography.fontFamily,
    fontSize: typography.sizes.sm,
    color: colors.primary,
    textAlign: 'center',
    cursor: 'pointer',
    marginTop: spacing.md,
  };

  return (
    <div style={containerStyle}>
      <NeoCard style={cardStyle}>
        <h1 style={titleStyle}>Verify OTP</h1>
        <p style={subtitleStyle}>Enter the code sent to {phoneNumber}</p>

        <form style={formStyle} onSubmit={handleVerify}>
          <NeoInput
            type="text"
            placeholder="Enter 6-digit code"
            value={otp}
            onChange={(e) => setOtp(e.target.value)}
            maxLength={6}
            fullWidth
            required
          />

          {error && (
            <p style={{ color: colors.error, fontSize: typography.sizes.sm, margin: 0 }}>
              {error}
            </p>
          )}

          <NeoButton type="submit" fullWidth loading={loading}>
            Verify
          </NeoButton>

          <p style={resendStyle}>Resend code</p>
        </form>
      </NeoCard>
    </div>
  );
};