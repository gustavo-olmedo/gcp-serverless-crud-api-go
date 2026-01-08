#!/usr/bin/env bash
set -e

PROJECT_ID=${PROJECT_ID:-demo-local}
EMULATOR_PORT=${EMULATOR_PORT:-8085}
APP_DIR=app

echo "▶ Starting Firestore emulator on port ${EMULATOR_PORT}..."
echo "▶ Project ID: ${PROJECT_ID}"
echo ""

# Start emulator in background
gcloud emulators firestore start \
  --host-port=localhost:${EMULATOR_PORT} \
  --quiet &

EMULATOR_PID=$!

# Ensure emulator is stopped on exit
trap "echo 'Stopping emulator'; kill ${EMULATOR_PID}" EXIT

echo "▶ Starting Go API using emulator..."
cd ${APP_DIR}

GOOGLE_CLOUD_PROJECT=${PROJECT_ID} \
FIRESTORE_EMULATOR_HOST=localhost:${EMULATOR_PORT} \
go run .
