import React, { useState } from 'react';
import { NeoButton, NeoCard } from '../components/common';
import { colors, typography, spacing, shadows, borderRadius } from '../utils/theme';

export const DriverDashboardPage: React.FC = () => {
  const [isOnline, setIsOnline] = useState(false);
  const [loading, setLoading] = useState(false);

  const handleToggleStatus = async () => {
    setLoading(true);
    setTimeout(() => {
      setIsOnline(!isOnline);
      setLoading(false);
    }, 500);
  };

  const containerStyle: React.CSSProperties = {
    padding: spacing.lg,
    maxWidth: '500px',
    margin: '0 auto',
  };

  const headerStyle: React.CSSProperties = {
    display: 'flex',
    justifyContent: 'space-between',
    alignItems: 'center',
    marginBottom: spacing.xl,
  };

  const titleStyle: React.CSSProperties = {
    fontFamily: typography.fontFamily,
    fontSize: typography.sizes.xxl,
    fontWeight: typography.weights.bold,
    color: colors.textDark,
  };

  const statusBadgeStyle: React.CSSProperties = {
    padding: spacing.sm + ' ' + spacing.md,
    borderRadius: borderRadius.full,
    background: isOnline ? colors.success : colors.textLight,
    color: colors.white,
    fontFamily: typography.fontFamily,
    fontSize: typography.sizes.sm,
    fontWeight: typography.weights.semibold,
  };

  const statusCardStyle: React.CSSProperties = {
    display: 'flex',
    flexDirection: 'column',
    alignItems: 'center',
    padding: spacing.xxl,
    marginBottom: spacing.xl,
    background: colors.background,
    borderRadius: borderRadius.lg,
    boxShadow: shadows.raised,
  };

  const statusTextStyle: React.CSSProperties = {
    fontFamily: typography.fontFamily,
    fontSize: typography.sizes.xxxl,
    fontWeight: typography.weights.bold,
    color: isOnline ? colors.success : colors.textLight,
    marginBottom: spacing.md,
  };

  const earningsCardStyle: React.CSSProperties = {
    display: 'grid',
    gridTemplateColumns: '1fr 1fr',
    gap: spacing.md,
    marginBottom: spacing.xl,
  };

  const earningsItemStyle: React.CSSProperties = {
    padding: spacing.lg,
    background: colors.background,
    borderRadius: borderRadius.md,
    boxShadow: shadows.soft,
    textAlign: 'center',
  };

  const earningsLabelStyle: React.CSSProperties = {
    fontFamily: typography.fontFamily,
    fontSize: typography.sizes.sm,
    color: colors.textLight,
    marginBottom: spacing.xs,
  };

  const earningsValueStyle: React.CSSProperties = {
    fontFamily: typography.fontFamily,
    fontSize: typography.sizes.xxl,
    fontWeight: typography.weights.bold,
    color: colors.textDark,
  };

  const tripCardStyle: React.CSSProperties = {
    padding: spacing.lg,
    background: colors.background,
    borderRadius: borderRadius.md,
    boxShadow: shadows.raised,
    marginBottom: spacing.md,
  };

  const tripLabelStyle: React.CSSProperties = {
    fontFamily: typography.fontFamily,
    fontSize: typography.sizes.sm,
    color: colors.textLight,
    marginBottom: spacing.xs,
  };

  const tripValueStyle: React.CSSProperties = {
    fontFamily: typography.fontFamily,
    fontSize: typography.sizes.md,
    fontWeight: typography.weights.medium,
    color: colors.textDark,
  };

  return (
    <div style={containerStyle}>
      <div style={headerStyle}>
        <h1 style={titleStyle}>Driver</h1>
        <span style={statusBadgeStyle}>{isOnline ? 'Online' : 'Offline'}</span>
      </div>

      <NeoCard style={statusCardStyle}>
        <p style={statusTextStyle}>{isOnline ? 'You are online' : 'You are offline'}</p>
        <NeoButton
          onClick={handleToggleStatus}
          loading={loading}
          style={{
            background: isOnline ? colors.error : colors.success,
            color: colors.white,
            minWidth: '200px',
          }}
        >
          {isOnline ? 'Go Offline' : 'Go Online'}
        </NeoButton>
      </NeoCard>

      <div style={earningsCardStyle}>
        <NeoCard style={earningsItemStyle} variant="flat">
          <p style={earningsLabelStyle}>Today's Earnings</p>
          <p style={earningsValueStyle}>$127.50</p>
        </NeoCard>
        <NeoCard style={earningsItemStyle} variant="flat">
          <p style={earningsLabelStyle}>Total Trips</p>
          <p style={earningsValueStyle}>12</p>
        </NeoCard>
      </div>

      <h2 style={{ ...titleStyle, fontSize: typography.sizes.lg, marginBottom: spacing.md }}>
        Recent Trips
      </h2>

      <div style={tripCardStyle}>
        <p style={tripLabelStyle}>Pickup</p>
        <p style={tripValueStyle}>123 Main St, San Francisco</p>
        <p style={{ ...tripLabelStyle, marginTop: spacing.sm }}>Dropoff</p>
        <p style={tripValueStyle}>456 Oak Ave, San Francisco</p>
        <p style={{ ...tripLabelStyle, marginTop: spacing.sm }}>Fare</p>
        <p style={{ ...earningsValueStyle, color: colors.success }}>$24.50</p>
      </div>

      <NeoButton
        variant="flat"
        fullWidth
        onClick={() => {
          localStorage.removeItem('access_token');
          window.location.href = '/login';
        }}
      >
        Logout
      </NeoButton>
    </div>
  );
};