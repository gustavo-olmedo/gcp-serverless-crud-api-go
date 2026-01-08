resource "google_project_service" "run" {
  project = var.project_id
  service = "run.googleapis.com"
}

resource "google_project_service" "artifactregistry" {
  project = var.project_id
  service = "artifactregistry.googleapis.com"
}

resource "google_project_service" "firestore" {
  project = var.project_id
  service = "firestore.googleapis.com"
}

resource "google_project_service" "iam" {
  project = var.project_id
  service = "iam.googleapis.com"
}

resource "google_artifact_registry_repository" "repo" {
  depends_on = [ google_project_service.artifactregistry ]
  location = var.region
  repository_id = var.artifact_repo_id
  format = "DOCKER"
}

resource "google_firestore_database" "default" {
  depends_on = [ google_project_service.firestore ]
  name = "(default)"
  location_id = var.region
  type = "FIRESTORE_NATIVE"
}

resource "google_service_account" "run_sa" {
  depends_on = [ google_project_service.iam ]
  account_id = "${var.service_name}-sa"
  display_name = "Cloud Run service account for ${var.service_name}"
}

resource "google_project_iam_member" "firestore_access" {
  project = var.project_id
  role = "roles/datastore.user"
  member = "serviceAccount:${google_service_account.run_sa.email}"
}