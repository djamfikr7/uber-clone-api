import { test, expect } from '@playwright/test';

test.describe('User Authentication', () => {
  test('should display login page', async ({ page }) => {
    await page.goto('/login');
    await expect(page.locator('h1')).toContainText('Uber Clone');
    await expect(page.locator('input[type="tel"]')).toBeVisible();
    await expect(page.locator('button[type="submit"]')).toContainText('Continue');
  });

  test('should show validation error for invalid phone number', async ({ page }) => {
    await page.goto('/login');
    await page.fill('input[type="tel"]', '');
    await page.click('button[type="submit"]');
    await expect(page.locator('text=phone')).toBeVisible();
  });

  test('should navigate to OTP verification page after sending OTP', async ({ page }) => {
    await page.goto('/login');
    await page.fill('input[type="tel"]', '+1234567890');
    await page.click('button[type="submit"]');
    await expect(page).toHaveURL(/\/verify-otp/);
  });
});

test.describe('Dashboard', () => {
  test.beforeEach(async ({ page }) => {
    localStorage.setItem('access_token', 'test_token');
    await page.goto('/dashboard');
  });

  test('should display dashboard with booking options', async ({ page }) => {
    await expect(page.locator('h1')).toContainText('Where to?');
    await expect(page.locator('text=Select your ride')).toBeVisible();
  });

  test('should show vehicle options', async ({ page }) => {
    await expect(page.locator('text=UberX')).toBeVisible();
    await expect(page.locator('text=Uber Comfort')).toBeVisible();
    await expect(page.locator('text=Uber Black')).toBeVisible();
    await expect(page.locator('text=Uber XL')).toBeVisible();
  });

  test('should select a vehicle type', async ({ page }) => {
    await page.click('text=Uber Comfort');
    await expect(page.locator('text=Request UBER COMFORT')).toBeVisible();
  });
});

test.describe('Driver Dashboard', () => {
  test.beforeEach(async ({ page }) => {
    localStorage.setItem('access_token', 'test_driver_token');
    await page.goto('/driver/dashboard');
  });

  test('should display driver dashboard', async ({ page }) => {
    await expect(page.locator('h1')).toContainText('Driver');
    await expect(page.locator('text=Online')).toBeVisible();
    await expect(page.locator('text=Offline')).toBeVisible();
  });

  test('should toggle online/offline status', async ({ page }) => {
    const toggleButton = page.locator('button:has-text("Go Online")');
    await toggleButton.click();
    await expect(page.locator('span:has-text("Online")')).toBeVisible();
  });
});