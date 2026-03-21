import React, { useState } from 'react';
import { NeoCard, NeoButton, NeoInput } from '../components/common';
import { VehicleSelector } from '../components/booking/VehicleSelector';
import { colors, typography, spacing } from '../utils/theme';
import { pricingService } from '../services/pricingService';

export const DashboardPage: React.FC = () => {
  const [pickup, setPickup] = useState('');
  const [dropoff, setDropoff] = useState('');
  const [selectedVehicle, setSelectedVehicle] = useState('economy');
  const [fareEstimate, setFareEstimate] = useState<any>(null);
  const [loading, setLoading] = useState(false);

  const handleGetEstimate = async () => {
    if (!pickup || !dropoff) return;
    setLoading(true);
    try {
      const estimate = await pricingService.calculateFare({
        vehicle_type: selectedVehicle,
        distance_km: 5.0,
        duration_minutes: 15,
      });
      setFareEstimate(estimate);
    } catch (err) {
      console.error('Failed to get estimate:', err);
    } finally {
      setLoading(false);
    }
  };

  const handleLogout = () => {
    localStorage.removeItem('access_token');
    localStorage.removeItem('refresh_token');
    window.location.href = '/login';
  };

  const containerStyle: React.CSSProperties = {
    padding: spacing.lg,
    maxWidth: '600px',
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

  const sectionStyle: React.CSSProperties = {
    marginBottom: spacing.xl,
  };

  const sectionTitleStyle: React.CSSProperties = {
    fontFamily: typography.fontFamily,
    fontSize: typography.sizes.lg,
    fontWeight: typography.weights.semibold,
    color: colors.textDark,
    marginBottom: spacing.md,
  };

  const estimateStyle: React.CSSProperties = {
    fontFamily: typography.fontFamily,
    fontSize: typography.sizes.xxl,
    fontWeight: typography.weights.bold,
    color: colors.primary,
    textAlign: 'center',
    padding: spacing.lg,
  };

  return (
    <div style={containerStyle}>
      <div style={headerStyle}>
        <h1 style={titleStyle}>Where to?</h1>
        <NeoButton variant="flat" onClick={handleLogout}>
          Logout
        </NeoButton>
      </div>

      <NeoCard style={sectionStyle}>
        <div style={{ display: 'flex', flexDirection: 'column', gap: spacing.md }}>
          <NeoInput
            label="Pickup location"
            placeholder="Enter pickup address"
            value={pickup}
            onChange={(e: any) => setPickup(e.target.value)}
            fullWidth
          />
          <NeoInput
            label="Dropoff location"
            placeholder="Enter destination"
            value={dropoff}
            onChange={(e: any) => setDropoff(e.target.value)}
            fullWidth
          />
          <NeoButton onClick={handleGetEstimate} loading={loading}>
            Get Estimate
          </NeoButton>
        </div>
      </NeoCard>

      <div style={sectionStyle}>
        <h2 style={sectionTitleStyle}>Select your ride</h2>
        <VehicleSelector onSelect={setSelectedVehicle} selected={selectedVehicle} />
      </div>

      {fareEstimate && (
        <NeoCard style={{ marginTop: spacing.lg }}>
          <p style={{ textAlign: 'center', color: colors.textLight, marginBottom: spacing.sm }}>
            Estimated Price
          </p>
          <p style={estimateStyle}>${fareEstimate.estimated_total?.toFixed(2)}</p>
          <NeoButton fullWidth>Request {selectedVehicle.toUpperCase()}</NeoButton>
        </NeoCard>
      )}
    </div>
  );
};