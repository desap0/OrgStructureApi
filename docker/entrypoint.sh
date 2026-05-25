#!/bin/sh
set -e

echo "Running database migrations..."

goose -dir /app/migrations postgres "$DATABASE_URL" up

echo "Starting API..."

exec /app/org-structure-api