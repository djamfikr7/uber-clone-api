import { test, expect } from '@playwright/test';

test.describe('Booking Flow', () => {
  test('should complete a booking flow', async ({ page }) => {
    await page.goto('/login');

    await page.fill('input[type="tel"]', '+1234567890');
    await page.click('button[type="submit"]');

    await expect(page).toHaveURL(/\/verify-otp/);

    await page.fill('input[placeholder*="code"]', '123456');
    await page.click('button[type="submit"]');

    await expect(page).toHaveURL('/dashboard');

    await expect(page.locator('h1')).toContainText('Where to?');
  });
});

test.describe('Price Estimation', () => {
  test('should calculate fare estimate', async ({ page }) => {
    localStorage.setItem('access_token', 'test_token');
    await page.goto('/dashboard');

    await page.fill('input[placeholder*="pickup"]', '123 Main St');
    await page.fill('input[placeholder*="destination"]', '456 Oak Ave');

    await page.click('button:has-text("Get Estimate")');

    await expect(page.locator('text=Estimated Price')).toBeVisible();
    await expect(page.locator('text=$')).toBeVisible();
  });
});