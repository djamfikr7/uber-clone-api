import React from 'react';
import { NeoButton, NeoCard } from '../../components/common';
import { colors, typography, spacing, shadows, borderRadius } from '../../utils/theme';

interface TripTrackerProps {
  tripStatus: 'confirmed' | 'arrived' | 'started' | 'completed';
  driverName?: string;
  vehicleInfo?: string;
  pickupAddress: string;
  dropoffAddress: string;
}

export const TripTracker: React.FC<TripTrackerProps> = ({
  tripStatus,
  driverName = 'John D.',
  vehicleInfo = 'Toyota Camry - ABC 123',
  pickupAddress,
  dropoffAddress,
}) => {
  const statusSteps = [
    { key: 'confirmed', label: 'Confirmed', completed: true },
    { key: 'arrived', label: 'Driver Arriving', completed: tripStatus === 'arrived' || tripStatus === 'started' || tripStatus === 'completed' },
    { key: 'started', label: 'Trip Started', completed: tripStatus === 'started' || tripStatus === 'completed' },
    { key: 'completed', label: 'Completed', completed: tripStatus === 'completed' },
  ];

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

  const mapPlaceholderStyle: React.CSSProperties = {
    height: '200px',
    background: `linear-gradient(135deg, ${colors.background} 0%, ${colors.backgroundDark} 100%)`,
    borderRadius: borderRadius.lg,
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'center',
    marginBottom: spacing.lg,
    boxShadow: shadows.soft,
  };

  return (
    <div style={containerStyle}>
      <div style={headerStyle}>
        <h1 style={titleStyle}>Your Trip</h1>
        <NeoButton variant="flat" style={{ fontSize: typography.sizes.sm }}>
          Help
        </NeoButton>
      </div>

      <div style={mapPlaceholderStyle}>
        <p style={{ color: colors.textLight, fontFamily: typography.fontFamily }}>
          Map View
        </p>
      </div>

      <NeoCard style={{ marginBottom: spacing.lg }}>
        <div style={{ display: 'flex', alignItems: 'center', marginBottom: spacing.md }}>
          <div style={{
            width: '12px',
            height: '12px',
            borderRadius: '50%',
            background: tripStatus === 'completed' ? colors.success : colors.primary,
            marginRight: spacing.sm,
          }} />
          <span style={{ fontFamily: typography.fontFamily, fontWeight: typography.weights.medium, color: colors.textDark }}>
            {driverName} - {vehicleInfo}
          </span>
        </div>

        <div>
          {statusSteps.map((step, index) => (
            <div key={step.key} style={{ display: 'flex', alignItems: 'flex-start' }}>
              <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center' }}>
                <div style={{
                  width: '24px',
                  height: '24px',
                  borderRadius: '50%',
                  background: step.completed ? colors.success : colors.backgroundDark,
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                }}>
                  {step.completed && (
                    <span style={{ color: colors.white, fontSize: '12px' }}>✓</span>
                  )}
                </div>
                {index < statusSteps.length - 1 && (
                  <div style={{
                    width: '2px',
                    height: '30px',
                    background: step.completed ? colors.success : colors.backgroundDark,
                  }} />
                )}
              </div>
              <div style={{ marginLeft: spacing.md, paddingBottom: index < statusSteps.length - 1 ? spacing.lg : 0 }}>
                <p style={{
                  fontFamily: typography.fontFamily,
                  fontWeight: step.completed ? typography.weights.semibold : typography.weights.regular,
                  color: step.completed ? colors.textDark : colors.textLight,
                  margin: 0,
                }}>
                  {step.label}
                </p>
                {step.key === 'arrived' && step.completed && (
                  <p style={{ fontFamily: typography.fontFamily, fontSize: typography.sizes.xs, color: colors.textLight, margin: '4px 0 0' }}>
                    Driver is nearby
                  </p>
                )}
              </div>
            </div>
          ))}
        </div>
      </NeoCard>

      <NeoCard style={{ marginBottom: spacing.lg }}>
        <div style={{ marginBottom: spacing.md }}>
          <p style={{ fontFamily: typography.fontFamily, fontSize: typography.sizes.xs, color: colors.textLight, marginBottom: spacing.xs }}>
            PICKUP
          </p>
          <p style={{ fontFamily: typography.fontFamily, fontSize: typography.sizes.md, color: colors.textDark, margin: 0 }}>
            {pickupAddress}
          </p>
        </div>
        <div>
          <p style={{ fontFamily: typography.fontFamily, fontSize: typography.sizes.xs, color: colors.textLight, marginBottom: spacing.xs }}>
            DROPOFF
          </p>
          <p style={{ fontFamily: typography.fontFamily, fontSize: typography.sizes.md, color: colors.textDark, margin: 0 }}>
            {dropoffAddress}
          </p>
        </div>
      </NeoCard>

      <NeoButton fullWidth>Cancel Trip</NeoButton>
    </div>
  );
};