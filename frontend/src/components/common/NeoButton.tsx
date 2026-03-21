import React, { forwardRef } from 'react';
import { colors, shadows, borderRadius, typography, transitions } from '../../utils/theme';

interface NeoButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'raised' | 'pressed' | 'flat';
  size?: 'sm' | 'md' | 'lg';
  fullWidth?: boolean;
  icon?: React.ReactNode;
  loading?: boolean;
}

export const NeoButton = forwardRef<HTMLButtonElement, NeoButtonProps>(
  ({ variant = 'raised', size = 'md', fullWidth, icon, loading, children, style, ...props }, ref) => {
    const baseStyle: React.CSSProperties = {
      display: 'inline-flex',
      alignItems: 'center',
      justifyContent: 'center',
      gap: '8px',
      fontFamily: typography.fontFamily,
      fontWeight: typography.weights.medium,
      border: 'none',
      cursor: props.disabled ? 'not-allowed' : 'pointer',
      transition: transitions.normal,
      outline: 'none',
      width: fullWidth ? '100%' : 'auto',
      opacity: props.disabled ? 0.6 : 1,
    };

    const sizeStyles: Record<string, React.CSSProperties> = {
      sm: { padding: '8px 16px', fontSize: typography.sizes.sm, borderRadius: borderRadius.sm },
      md: { padding: '12px 24px', fontSize: typography.sizes.md, borderRadius: borderRadius.md },
      lg: { padding: '16px 32px', fontSize: typography.sizes.lg, borderRadius: borderRadius.lg },
    };

    const variantStyles: Record<string, React.CSSProperties> = {
      raised: {
        background: colors.background,
        boxShadow: shadows.raised,
        color: colors.text,
      },
      pressed: {
        background: colors.background,
        boxShadow: shadows.pressed,
        color: colors.primary,
      },
      flat: {
        background: 'transparent',
        color: colors.primary,
      },
    };

    return (
      <button
        ref={ref}
        style={{ ...baseStyle, ...sizeStyles[size], ...variantStyles[variant], ...style }}
        {...props}
      >
        {icon && <span style={{ display: 'flex' }}>{icon}</span>}
        {loading ? 'Loading...' : children}
      </button>
    );
  }
);

NeoButton.displayName = 'NeoButton';