#!/usr/bin/env bash
set -e

PROJECT_ID=${PROJECT_ID:?PROJECT_ID is required}
REGION=${REGION:-us-east1}
IMAGE_NAME=${IMAGE_NAME:-crud-api-go}
APP_DIR=app

IMAGE="${REGION}-docker.pkg.dev/${PROJECT_ID}/containers/${IMAGE_NAME}:latest"

echo "▶ Building Docker image: ${IMAGE}"
echo ""

gcloud config set project "${PROJECT_ID}" >/dev/null

echo "▶ Configuring Docker auth for Artifact Registry..."
gcloud auth configure-docker "${REGION}-docker.pkg.dev" --quiet

echo "▶ Building image..."
docker build -t "${IMAGE}" "./${APP_DIR}"

echo "▶ Pushing image..."
docker push "${IMAGE}"

echo ""
echo "✅ Image pushed successfully:"
echo "   ${IMAGE}"
