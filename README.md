# GCP Serverless CRUD API (Go)

This repository contains a **production-ready serverless CRUD API** built with **Go**, deployed on **Google Cloud Run**, using **Firestore** as the database and **Terraform** for infrastructure as code.

The project is designed to be:

- A **GitHub portfolio project**
- A **reference template** for quickly creating and deploying APIs on GCP
- A **clean example** of local development with emulators and production deployment

---

## Architecture

- Go HTTP API (standard `net/http`)
- Google Cloud Run (container-based, pay-per-use)
- Firestore (Native mode)
- Terraform for infrastructure
- Firestore Emulator for local development
- Docker for container builds
- Makefile for developer workflow

---

## Requirements

You need the following tools installed locally:

- Go 1.22+
- Docker
- Google Cloud SDK (`gcloud`)
- Terraform 1.6+
- A Google Cloud project

Verify:

```bash
go version
docker --version
gcloud --version
terraform -version
```

You must also be authenticated with GCP:

```bash
gcloud auth login
gcloud auth application-default login
```

---

## Repository Structure

```text
gcp-serverless-crud-api-go/
├── app/                # Go API source code
├── infra/              # Terraform infrastructure
├── scripts/            # Shell scripts (dev, deploy, destroy)
├── Makefile            # Developer interface
└── README.md
```

---

## Local Development (Firestore Emulator)

Run the API locally using the Firestore emulator:

```bash
make dev
```

What this does:

- Starts the Firestore emulator
- Runs the Go API locally
- No cloud resources are used
- No cost

The API will be available at:

```text
http://localhost:8080
```

---

## API Usage Examples

### Base URL setup

For local testing:

```bash
export BASE_URL="http://localhost:8080"
```

For Cloud Run (URL fetched dynamically):

```bash
export BASE_URL=$(gcloud run services describe crud-api-go --region us-east1 --format='value(status.url)')
```

---

### A. Create Item (POST)

```bash
RESPONSE=$(curl -s -X POST "$BASE_URL/items" \
  -H "Content-Type: application/json" \
  -d '{"name": "Master Sword", "description": "Legendary blade"}')

echo $RESPONSE | jq
```

Extract the ID for later steps:

```bash
ITEM_ID=$(echo $RESPONSE | jq -r '.item.id')
```

---

### B. List All Items (GET)

```bash
curl -s "$BASE_URL/items" | jq
```

---

### C. Get Specific Item (GET)

```bash
curl -s "$BASE_URL/items/$ITEM_ID" | jq
```

---

### D. Update Item (PUT)

```bash
curl -s -X PUT "$BASE_URL/items/$ITEM_ID" \
  -H "Content-Type: application/json" \
  -d '{"name": "Master Sword +1", "description": "Tempered in fire"}' | jq
```

---

### E. Delete Item (DELETE)

```bash
curl -v -X DELETE "$BASE_URL/items/$ITEM_ID"
```

---

## Makefile Commands

### Local development

```bash
make run
```

Run the API locally without Firestore.

```bash
make dev
```

Run the API locally using the Firestore emulator.

---

### Production build and deploy

All production commands require:

```bash
ENV=prod
PROJECT_ID=<your-gcp-project>
```

Build and push the Docker image:

```bash
ENV=prod PROJECT_ID=my-project make prod-build-push
```

Apply infrastructure (safe to run multiple times):

```bash
ENV=prod PROJECT_ID=my-project make infra-apply
```

Full deploy (recommended):

```bash
ENV=prod PROJECT_ID=my-project make deploy
```

---

### Destroy infrastructure

Remove all cloud resources:

```bash
ENV=prod PROJECT_ID=my-project make destroy
```

---

## Workflow Summary

Correct production workflow:

1. **Provision infrastructure (first time only)**

   ```bash
   ENV=prod PROJECT_ID=my-project make infra-apply
   ```

   This enables APIs, creates Firestore, Artifact Registry, IAM, and Cloud Run service.

2. **Deploy application code**

   ```bash
   ENV=prod PROJECT_ID=my-project make deploy
   ```

   This builds the Docker image, pushes it, and updates Cloud Run.

3. **Iterate on changes**

   - Make code changes
   - Commit
   - Re-run:
     ```bash
     ENV=prod PROJECT_ID=my-project make deploy
     ```

4. **Local development (any time)**

   ```bash
   make dev
   ```

5. **Destroy everything when finished**
   ```bash
   ENV=prod PROJECT_ID=my-project make destroy
   ```

---

## Notes

- Cloud Run is fully serverless and pay-per-use
- Firestore emulator is used only in development
- Production uses real Firestore automatically
- Terraform `apply` is idempotent and safe to re-run
- Scripts are executable and tracked by Git

---

## Use Cases

This project can be used as:

- A personal portfolio project
- A starting point for new GCP APIs
- A reference for Go + Cloud Run deployments
- A template for emulator-based local development

---

## License

MIT (or choose your preferred license)
