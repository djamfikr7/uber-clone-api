import React, { forwardRef } from 'react';
import { colors, shadows, borderRadius, typography, transitions } from '../../utils/theme';

interface NeoInputProps extends React.InputHTMLAttributes<HTMLInputElement> {
  label?: string;
  error?: string;
  icon?: React.ReactNode;
  fullWidth?: boolean;
}

export const NeoInput = forwardRef<HTMLInputElement, NeoInputProps>(
  ({ label, error, icon, fullWidth, style, ...props }, ref) => {
    const containerStyle: React.CSSProperties = {
      display: 'flex',
      flexDirection: 'column',
      gap: '8px',
      width: fullWidth ? '100%' : 'auto',
    };

    const inputWrapperStyle: React.CSSProperties = {
      display: 'flex',
      alignItems: 'center',
      gap: '12px',
      padding: '12px 16px',
      background: colors.background,
      borderRadius: borderRadius.md,
      boxShadow: shadows.pressed,
      transition: transitions.normal,
    };

    const inputStyle: React.CSSProperties = {
      flex: 1,
      border: 'none',
      background: 'transparent',
      fontFamily: typography.fontFamily,
      fontSize: typography.sizes.md,
      color: colors.text,
      outline: 'none',
    };

    const labelStyle: React.CSSProperties = {
      fontFamily: typography.fontFamily,
      fontSize: typography.sizes.sm,
      fontWeight: typography.weights.medium,
      color: colors.textDark,
    };

    const errorStyle: React.CSSProperties = {
      fontFamily: typography.fontFamily,
      fontSize: typography.sizes.xs,
      color: colors.error,
    };

    return (
      <div style={containerStyle}>
        {label && <label style={labelStyle}>{label}</label>}
        <div style={inputWrapperStyle}>
          {icon && <span style={{ display: 'flex', color: colors.textLight }}>{icon}</span>}
          <input ref={ref} style={{ ...inputStyle, ...style }} {...props} />
        </div>
        {error && <span style={errorStyle}>{error}</span>}
      </div>
    );
  }
);

NeoInput.displayName = 'NeoInput';