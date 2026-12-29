#!/usr/bin/env bash
# Run the published backend and web images, without rebuilding them.
set -euo pipefail

digests_file=$1
backend=$(jq -er '.backend' "$digests_file")
web=$(jq -er '.web' "$digests_file")

docker pull --platform linux/amd64 "$backend"
docker pull --platform linux/amd64 "$web"
docker image inspect --format '{{.Os}}/{{.Architecture}}' "$backend" "$web"

network=ci-published
docker network create "$network"
cleanup() {
  status=$?
  if [ "$status" -ne 0 ]; then
    docker ps -a || true
    for container in published-db published-api published-worker published-web; do
      if docker container inspect "$container" >/dev/null 2>&1; then
        docker logs "$container" || true
      fi
    done
  fi
  docker rm -f published-web published-worker published-api published-db >/dev/null 2>&1 || true
  docker network rm "$network" >/dev/null 2>&1 || true
  trap - EXIT
  exit "$status"
}
trap cleanup EXIT

docker run -d --name published-db --network "$network" \
  -e POSTGRES_DB=queue -e POSTGRES_USER=queue -e POSTGRES_PASSWORD=ci-demo \
  postgres:17-alpine
for attempt in {1..30}; do
  if docker exec published-db pg_isready -h 127.0.0.1 -U queue -d queue >/dev/null 2>&1; then
    break
  fi
  sleep 1
done
docker exec published-db pg_isready -h 127.0.0.1 -U queue -d queue

database_url='postgres://queue:ci-demo@published-db:5432/queue?sslmode=disable'
docker run --rm --network "$network" -e DATABASE_URL="$database_url" \
  "$backend" migrate
docker run -d --name published-api --network "$network" --network-alias api \
  -e DATABASE_URL="$database_url" -p 127.0.0.1:18087:8080 \
  "$backend" api
docker run -d --name published-worker --network "$network" \
  -e DATABASE_URL="$database_url" -e WORKER_INTERVAL=1s \
  "$backend" worker
docker run -d --name published-web --network "$network" \
  -p 127.0.0.1:18088:8080 "$web"

bash scripts/smoke.sh http://127.0.0.1:18088
