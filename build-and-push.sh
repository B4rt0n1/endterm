#!/bin/bash
set -e  # Exit on any error

# --- Configuration -------------------------------------------------
# Set your Docker Hub username or private registry here
# Option 1: Pass as argument: ./build-and-push.sh yourusername
# Option 2: Set environment variable: export DOCKER_USERNAME=yourusername
# Option 3: Edit the line below directly
DOCKER_USERNAME="${1:-${DOCKER_USERNAME}}"
if [ -z "$DOCKER_USERNAME" ]; then
    echo "ERROR: Please provide your Docker username as first argument or set DOCKER_USERNAME env var."
    echo "Usage: $0 <docker-username>"
    exit 1
fi

# List of services in the order you want to build/push
SERVICES=(
    "auth-service"
    "user-service"
    "product-service"
    "order-service"
    "payment-service"
    "notification-service"
    "frontend"
)

# Optionally, set a specific tag (default: latest)
TAG="${2:-latest}"

# ------------------------------------------------------------------

echo "🚀 Starting build and push for ${#SERVICES[@]} services..."
echo "Using Docker username: $DOCKER_USERNAME"
echo "Tag: $TAG"
echo

for SERVICE in "${SERVICES[@]}"; do
    echo "========================================="
    echo "📦 Processing: $SERVICE"
    echo "========================================="

    IMAGE_NAME="$DOCKER_USERNAME/$SERVICE:$TAG"
    CONTEXT_DIR="./$SERVICE"

    # Check if the service directory exists
    if [ ! -d "$CONTEXT_DIR" ]; then
        echo "❌ ERROR: Directory '$CONTEXT_DIR' does not exist. Skipping $SERVICE."
        continue
    fi

    # Build the Docker image
    echo "🔨 Building $IMAGE_NAME from $CONTEXT_DIR ..."
    docker build -t "$IMAGE_NAME" "$CONTEXT_DIR"

    # Push the image
    echo "📤 Pushing $IMAGE_NAME ..."
    docker push "$IMAGE_NAME"

    echo "✅ Successfully built and pushed $SERVICE"
    echo
done

echo "🎉 All services processed successfully!"