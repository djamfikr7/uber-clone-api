#!/bin/bash

set -e

echo "=== Uber Clone Frontend - Production Deployment ==="

# Configuration
S3_BUCKET="uber-clone-frontend-prod"
CLOUDFRONT_DISTRIBUTION="E2XXXXXXXXXXXXX"
REGION="us-east-1"
ENV="production"
BACKUP_BUCKET="uber-clone-frontend-backup"

echo "1. Building frontend for production..."
cd "$(dirname "$0")/.."
npm run build:prod

echo ""
echo "2. Creating backup of current production..."
TIMESTAMP=$(date +%Y%m%d_%H%M%S)
aws s3 sync s3://$S3_BUCKET/ s3://$BACKUP_BUCKET/backup_$TIMESTAMP/ --delete

echo ""
echo "3. Uploading to S3 with optimal caching..."
aws s3 sync dist/ s3://$S3_BUCKET/ \
    --delete \
    --cache-control "public, max-age=31536000, immutable" \
    --exclude "*.html" \
    --exclude "*.js" \
    --exclude "*.css"
aws s3 sync dist/ s3://$S3_BUCKET/ \
    --delete \
    --cache-control "public, no-cache, must-revalidate" \
    --content-type "text/html" \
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
echo "4. Invalidating CloudFront cache..."
aws cloudfront create-invalidation \
    --distribution-id $CLOUDFRONT_DISTRIBUTION \
    --paths "/*" \
    --region $REGION

echo ""
echo "5. Running health checks..."
DEPLOY_URL="https://uber-clone.example.com"
if curl -sf "$DEPLOY_URL" > /dev/null; then
    echo "✓ Main page loads successfully"
else
    echo "✗ Main page failed to load"
    exit 1
fi

# Check critical pages
PAGES=("/" "/login" "/dashboard")
for page in "${PAGES[@]}"; do
    HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" "$DEPLOY_URL$page")
    if [ "$HTTP_CODE" = "200" ] || [ "$HTTP_CODE" = "301" ] || [ "$HTTP_CODE" = "302" ]; then
        echo "✓ $page loads (HTTP $HTTP_CODE)"
    else
        echo "✗ $page failed (HTTP $HTTP_CODE)"
    fi
done

echo ""
echo "6. Sending deployment notification..."
# Add your notification webhook here
# curl -X POST "$WEBHOOK_URL" -d "{\"text\": \"Production deployed successfully at $TIMESTAMP\"}"

echo ""
echo "=== Production deployment complete ==="
echo "URL: $DEPLOY_URL"
echo "Timestamp: $TIMESTAMP"
echo "Backup location: s3://$BACKUP_BUCKET/backup_$TIMESTAMP/"
