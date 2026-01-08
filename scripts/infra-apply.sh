#!/usr/bin/env bash
set -e

PROJECT_ID=${PROJECT_ID:?PROJECT_ID is required}
REGION=${REGION:-us-east1}
IMAGE_NAME=${IMAGE_NAME:-crud-api-go}

IMAGE="${REGION}-docker.pkg.dev/${PROJECT_ID}/containers/${IMAGE_NAME}:latest"

echo "▶ Applying Terraform"
echo "▶ Project: ${PROJECT_ID}"
echo "▶ Region: ${REGION}"
echo "▶ Image: ${IMAGE}"
echo ""

cd infra

terraform init

terraform apply \
  -var="project_id=${PROJECT_ID}" \
  -var="region=${REGION}" \
  -var="image=${IMAGE}"
