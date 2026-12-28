#!/usr/bin/env bash
# Проверяем всю цепочку через один публичный путь web → api → БД → worker.
set -euo pipefail

base=${1:-http://127.0.0.1:18086}
url="${base%/}/api/jobs"
for tool in curl jq; do
  command -v "$tool" >/dev/null || { echo "Для проверки нужен $tool" >&2; exit 1; }
done

# После запуска Compose API может ещё подключаться к БД.
for attempt in {1..15}; do
  if curl -fs --max-time 3 "$url" | jq -e '.jobs | type == "array"' >/dev/null; then
    break
  fi
  if (( attempt == 15 )); then
    echo "Нет ответа со списком задач от $url. Проверьте web, api и миграцию." >&2
    exit 1
  fi
  sleep 1
done

job=$(curl -fsS --max-time 6 -H 'Content-Type: application/json' \
  --data '{"text":"привет, DevOps"}' "$url")
id=$(jq -er 'select(.status == "pending") | .id | numbers' <<< "$job")
echo "Создана задача #$id, статус pending"

for attempt in {1..30}; do
  if curl -fsS --max-time 6 "$url" | jq -e --argjson id "$id" \
    'any(.jobs[]; .id == $id and .status == "done" and .result == "ПРИВЕТ, DEVOPS" and .processed_at != null)' >/dev/null; then
    echo "OK — задача #$id выполнена, результат ПРИВЕТ, DEVOPS"
    exit 0
  fi
  sleep 1
done

echo "Задача #$id не прошла проверку. Проверьте worker, размер очереди и результат." >&2
exit 1
