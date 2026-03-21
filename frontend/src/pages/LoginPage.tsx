import React, { useState } from 'react';
import { NeoButton, NeoInput, NeoCard } from '../components/common';
import { authService } from '../services/authService';
import { colors, typography, spacing } from '../utils/theme';
import { PhoneIcon } from '../assets/icons';

export const LoginPage: React.FC = () => {
  const [phoneNumber, setPhoneNumber] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const handleSendOtp = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);

    try {
      await authService.sendOtp(phoneNumber);
      window.location.href = `/verify-otp?phone=${encodeURIComponent(phoneNumber)}`;
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to send OTP. Please try again.');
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
    fontSize: typography.sizes.xxxl,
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

  return (
    <div style={containerStyle}>
      <NeoCard style={cardStyle}>
        <h1 style={titleStyle}>Uber Clone</h1>
        <p style={subtitleStyle}>Enter your phone number to continue</p>

        <form style={formStyle} onSubmit={handleSendOtp}>
          <NeoInput
            type="tel"
            placeholder="+1 234 567 8900"
            value={phoneNumber}
            onChange={(e) => setPhoneNumber(e.target.value)}
            icon={<PhoneIcon />}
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
        </form>
      </NeoCard>
    </div>
  );
};