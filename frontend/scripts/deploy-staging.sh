#!/bin/bash

set -e

echo "=== Uber Clone Frontend - Staging Deployment ==="

# Configuration
S3_BUCKET="uber-clone-frontend-staging"
CLOUDFRONT_DISTRIBUTION="E2XXXXXXXXXXXXX"
REGION="us-east-1"
ENV="staging"

echo "1. Building frontend for staging..."
cd "$(dirname "$0")/.."
npm run build:staging

echo ""
echo "2. Uploading to S3..."
aws s3 sync dist/ s3://$S3_BUCKET/ \
    --delete \
    --cache-control "public, max-age=3600" \
    --exclude "*.html" \
    --exclude "*.js" \
    --exclude "*.css"
aws s3 sync dist/ s3://$S3_BUCKET/ \
    --delete \
    --cache-control "public, no-cache" \
    --exclude "*" \
    --include "*.html"
aws s3 sync dist/ s3://$S3_BUCKET/ \
    --delete \
    --content-type "application/javascript" \
    --cache-control "public, max-age=31536000, immutable" \
    --include "*.js"
aws s3 sync dist/ s3://$S3_BUCKET/ \
    --delete \
    --content-type "text/css" \
    --cache-control "public, max-age=31536000, immutable" \
    --include "*.css"

echo ""
echo "3. Invalidating CloudFront cache..."
aws cloudfront create-invalidation \
    --distribution-id $CLOUDFRONT_DISTRIBUTION \
    --paths "/*" \
    --region $REGION

echo ""
echo "4. Verifying deployment..."
DEPLOY_URL="https://staging.uber-clone.example.com"
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" $DEPLOY_URL)
if [ "$HTTP_CODE" = "200" ]; then
    echo "✓ Deployment successful! Site at: $DEPLOY_URL"
else
    echo "✗ Deployment verification failed. HTTP code: $HTTP_CODE"
fi

echo ""
echo "=== Staging deployment complete ==="
