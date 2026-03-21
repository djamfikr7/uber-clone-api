import React from 'react';
import { NeoButton, NeoCard } from '../../components/common';
import { colors, typography, spacing, shadows, borderRadius } from '../../utils/theme';

interface PaymentConfirmationProps {
  amount: number;
  currency?: string;
  tripId: string;
  onConfirm: () => void;
  onCancel: () => void;
}

export const PaymentConfirmation: React.FC<PaymentConfirmationProps> = ({
  amount,
  currency: _currency = 'USD',
  tripId,
  onConfirm,
  onCancel,
}) => {
  const containerStyle: React.CSSProperties = {
    padding: spacing.lg,
    maxWidth: '400px',
    margin: '0 auto',
  };

  const headerStyle: React.CSSProperties = {
    textAlign: 'center',
    marginBottom: spacing.xl,
  };

  const titleStyle: React.CSSProperties = {
    fontFamily: typography.fontFamily,
    fontSize: typography.sizes.xxl,
    fontWeight: typography.weights.bold,
    color: colors.textDark,
    marginBottom: spacing.sm,
  };

  const subtitleStyle: React.CSSProperties = {
    fontFamily: typography.fontFamily,
    fontSize: typography.sizes.md,
    color: colors.textLight,
  };

  const amountStyle: React.CSSProperties = {
    fontFamily: typography.fontFamily,
    fontSize: '48px',
    fontWeight: typography.weights.bold,
    color: colors.textDark,
    textAlign: 'center',
    padding: spacing.xl,
    background: colors.background,
    borderRadius: borderRadius.lg,
    boxShadow: shadows.soft,
    marginBottom: spacing.lg,
  };

  const methodCardStyle: React.CSSProperties = {
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'space-between',
    padding: spacing.lg,
    background: colors.background,
    borderRadius: borderRadius.md,
    boxShadow: shadows.raised,
    marginBottom: spacing.lg,
  };

  const methodLabelStyle: React.CSSProperties = {
    fontFamily: typography.fontFamily,
    fontSize: typography.sizes.sm,
    color: colors.textLight,
  };

  const methodValueStyle: React.CSSProperties = {
    fontFamily: typography.fontFamily,
    fontSize: typography.sizes.md,
    fontWeight: typography.weights.medium,
    color: colors.textDark,
  };

  const buttonGroupStyle: React.CSSProperties = {
    display: 'flex',
    flexDirection: 'column',
    gap: spacing.md,
  };

  return (
    <div style={containerStyle}>
      <div style={headerStyle}>
        <h1 style={titleStyle}>Confirm Payment</h1>
        <p style={subtitleStyle}>Trip #{tripId.slice(0, 8)}</p>
      </div>

      <div style={amountStyle}>
        ${amount.toFixed(2)}
      </div>

      <NeoCard style={methodCardStyle} variant="flat">
        <div>
          <p style={methodLabelStyle}>Payment Method</p>
          <p style={methodValueStyle}>Visa **** 4242</p>
        </div>
        <span style={{ color: colors.primary }}>Change</span>
      </NeoCard>

      <div style={buttonGroupStyle}>
        <NeoButton onClick={onConfirm}>
          Pay ${amount.toFixed(2)}
        </NeoButton>
        <NeoButton variant="flat" onClick={onCancel}>
          Cancel
        </NeoButton>
      </div>
    </div>
  );
};