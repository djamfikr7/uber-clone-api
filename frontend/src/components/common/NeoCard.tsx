import React from 'react';
import { colors, shadows, borderRadius } from '../../utils/theme';

interface NeoCardProps {
  children: React.ReactNode;
  variant?: 'raised' | 'flat' | 'floating';
  padding?: 'none' | 'sm' | 'md' | 'lg';
  style?: React.CSSProperties;
}

export const NeoCard: React.FC<NeoCardProps> = ({ children, variant = 'raised', padding = 'md', style }) => {
  const paddingValues = {
    none: '0',
    sm: '12px',
    md: '20px',
    lg: '32px',
  };

  const variantShadows = {
    raised: shadows.raised,
    flat: 'none',
    floating: shadows.floating,
  };

  const cardStyle: React.CSSProperties = {
    background: colors.background,
    borderRadius: borderRadius.lg,
    boxShadow: variantShadows[variant],
    padding: paddingValues[padding],
    transition: 'all 0.3s ease',
  };

  return <div style={{ ...cardStyle, ...style }}>{children}</div>;
};