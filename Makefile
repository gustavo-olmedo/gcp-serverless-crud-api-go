# -----------------------
# Global configuration
# -----------------------
APP_DIR=app
PROJECT_ID?=demo-local
REGION?=us-east1
IMAGE_NAME?=crud-api-go
ENV?=dev

IMAGE=$(REGION)-docker.pkg.dev/$(PROJECT_ID)/containers/$(IMAGE_NAME):latest

# -----------------------
# Help
# -----------------------
.PHONY: help
help:
	@echo ""
	@echo "Environment:"
	@echo "  ENV=dev|prod        (default: dev)"
	@echo ""
	@echo "Local development:"
	@echo "  make dev            Start emulator + run API (one-shot)"
	@echo "  make run            Run API locally (no Firestore)"
	@echo ""
	@echo "Docker:"
	@echo "  make prod-build-push  Build & push Docker image (prod)"
	@echo ""
	@echo "Infrastructure:"
	@echo "  make infra-apply    Apply Terraform (prod only)"
	@echo "  make deploy         Build + push + terraform apply"
	@echo "  make destroy        Destroy all infrastructure"
	@echo ""

# -----------------------
# Local development
# -----------------------
.PHONY: dev
dev:
	@if [ "$(ENV)" != "dev" ]; then \
		echo "❌ dev target requires ENV=dev"; exit 1; \
	fi
	PROJECT_ID=$(PROJECT_ID) scripts/dev.sh

.PHONY: run
run:
	cd $(APP_DIR) && go run .

# -----------------------
# Docker
# -----------------------
.PHONY: prod-build-push
prod-build-push:
	@if [ "$(ENV)" != "prod" ]; then \
		echo "❌ prod-build-push requires ENV=prod"; exit 1; \
	fi
	PROJECT_ID=$(PROJECT_ID) REGION=$(REGION) IMAGE_NAME=$(IMAGE_NAME) \
	scripts/prod-build-push.sh

# -----------------------
# Infrastructure
# -----------------------
.PHONY: infra-apply
infra-apply:
	@if [ "$(ENV)" != "prod" ]; then \
		echo "❌ infra-apply requires ENV=prod"; exit 1; \
	fi
	PROJECT_ID=$(PROJECT_ID) REGION=$(REGION) IMAGE_NAME=$(IMAGE_NAME) \
	scripts/infra-apply.sh

.PHONY: deploy
deploy:
	@if [ "$(ENV)" != "prod" ]; then \
		echo "❌ deploy requires ENV=prod"; exit 1; \
	fi
	$(MAKE) prod-build-push
	$(MAKE) infra-apply

.PHONY: destroy
destroy:
	PROJECT_ID=$(PROJECT_ID) REGION=$(REGION) IMAGE_NAME=$(IMAGE_NAME) \
	scripts/infra-destroy.sh
