#!/usr/bin/env bash
# Воспроизводим приложение в новом namespace локального kind-кластера.
set -euo pipefail

namespace=${1:-lab-replay}
if [[ ! "$namespace" =~ ^[a-z]([-a-z0-9]*[a-z0-9])?$ ]] || [[ "$namespace" == lab ]]; then
  echo "Укажи новый namespace, например lab-replay" >&2
  exit 1
fi
if [[ $(kubectl config current-context) != kind-queue-lab ]]; then
  echo "Ожидается контекст kind-queue-lab" >&2
  exit 1
fi
if kubectl get namespace "$namespace" >/dev/null 2>&1; then
  echo "Namespace $namespace уже существует; нужен пустой namespace" >&2
  exit 1
fi
if [[ ! -f deploy/lab/db.secret.yaml ]]; then
  echo "Не найден локальный deploy/lab/db.secret.yaml" >&2
  exit 1
fi

kubectl create namespace "$namespace"

apply_manifest() {
  local manifest=$1
  sed "s/^  namespace: lab$/  namespace: $namespace/" "deploy/lab/$manifest" |
    kubectl -n "$namespace" apply -f -
}

apply_manifest configmap.yaml
apply_manifest db.secret.yaml
apply_manifest db-service.yaml
apply_manifest db-statefulset.yaml
kubectl -n "$namespace" rollout status statefulset/db --timeout=180s

apply_manifest db-migrate-job.yaml
kubectl -n "$namespace" wait --for=condition=complete job/db-migrate --timeout=120s

# Service api нужен до запуска Nginx: тот разрешает имя api при старте.
apply_manifest api-service.yaml
apply_manifest api-deployment.yaml
apply_manifest worker-deployment.yaml
apply_manifest web-service.yaml
apply_manifest web-deployment.yaml
kubectl -n "$namespace" rollout status deployment/api --timeout=120s
kubectl -n "$namespace" rollout status deployment/worker --timeout=120s
kubectl -n "$namespace" rollout status deployment/web --timeout=120s

echo "Приложение готово в namespace $namespace"
echo "В одном терминале: kubectl -n $namespace port-forward svc/web 18081:80"
echo "В другом: ./scripts/smoke.sh http://127.0.0.1:18081"
