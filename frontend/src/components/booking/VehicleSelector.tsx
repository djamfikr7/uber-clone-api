import React from 'react';
import { colors, typography, spacing } from '../../utils/theme';

interface VehicleOption {
  type: string;
  name: string;
  description: string;
  priceMultiplier: number;
}

const vehicleOptions: VehicleOption[] = [
  { type: 'economy', name: 'UberX', description: 'Affordable, everyday rides', priceMultiplier: 1.0 },
  { type: 'comfort', name: 'Uber Comfort', description: 'Newer cars with extra legroom', priceMultiplier: 1.5 },
  { type: 'premium', name: 'Uber Black', description: 'Premium rides in luxury cars', priceMultiplier: 2.5 },
  { type: 'xl', name: 'Uber XL', description: 'Rides for groups up to 6', priceMultiplier: 1.8 },
];

interface VehicleSelectorProps {
  onSelect: (vehicleType: string) => void;
  selected?: string;
}

export const VehicleSelector: React.FC<VehicleSelectorProps> = ({ onSelect, selected }) => {
  const containerStyle: React.CSSProperties = {
    display: 'flex',
    flexDirection: 'column',
    gap: spacing.md,
  };

  const headerStyle: React.CSSProperties = {
    fontFamily: typography.fontFamily,
    fontSize: typography.sizes.lg,
    fontWeight: typography.weights.semibold,
    color: colors.textDark,
    marginBottom: spacing.sm,
  };

  const rowStyle: React.CSSProperties = {
    display: 'flex',
    gap: spacing.md,
  };

  return (
    <div style={containerStyle}>
      <h3 style={headerStyle}>Choose a ride</h3>
      <div style={rowStyle}>
        {vehicleOptions.map((vehicle) => (
          <div
            key={vehicle.type}
            onClick={() => onSelect(vehicle.type)}
            style={{
              flex: 1,
              cursor: 'pointer',
              border: selected === vehicle.type ? `2px solid ${colors.primary}` : '2px solid transparent',
              borderRadius: '16px',
              padding: spacing.md,
              background: colors.background,
              boxShadow: selected === vehicle.type ? 'none' : '4px 4px 8px #A3B1C6, -4px -4px 8px #FFFFFF',
            }}
          >
            <h4 style={{ margin: 0, fontFamily: typography.fontFamily, fontSize: typography.sizes.md, color: colors.textDark }}>
              {vehicle.name}
            </h4>
            <p style={{ margin: '4px 0 0', fontFamily: typography.fontFamily, fontSize: typography.sizes.xs, color: colors.textLight }}>
              {vehicle.description}
            </p>
          </div>
        ))}
      </div>
    </div>
  );
};