#!/bin/bash

set -e

echo "=== Uber Clone Deployment Script ==="

export PATH=/home/fi/Downloads/go/go/bin:$PATH

REGION=${AWS_REGION:-us-east-1}
CLUSTER=${ECS_CLUSTER:-uber-clone-cluster}
SERVICES=("user-service" "driver-service" "trip-service" "pricing-service" "payment-service" "notification-service" "map-service" "api-gateway")

echo "Region: $REGION"
echo "Cluster: $CLUSTER"
echo ""

echo "1. Building all services..."
for service in "${SERVICES[@]}"; do
    echo "   Building $service..."
    cd "$(dirname "$0")/../services/$service"
    docker build -t uber-clone-$service:latest .
done

echo ""
echo "2. Pushing images to ECR..."
for service in "${SERVICES[@]}"; do
    REPO="$REGION.dkr.ecr.amazonaws.com/uber-clone-$service"
    echo "   Pushing to $REPO..."
    docker tag uber-clone-$service:latest $REPO:latest
    docker push $REPO:latest
done

echo ""
echo "3. Updating ECS services..."
for service in "${SERVICES[@]}"; do
    echo "   Updating $service..."
    aws ecs update-service \
        --cluster $CLUSTER \
        --service uber-clone-$service \
        --force-new-deployment \
        --region $REGION
done

echo ""
echo "4. Waiting for services to stabilize..."
aws ecs wait services-stable \
    --cluster $CLUSTER \
    --services "${SERVICES[@]}" \
    --region $REGION

echo ""
echo "=== Deployment complete ==="
