#!/bin/bash
migrate -path ./internal/infrastructure/database/migrations \
  -database "postgresql://postgres:postgres@localhost:5432/job_portal?sslmode=disable" up