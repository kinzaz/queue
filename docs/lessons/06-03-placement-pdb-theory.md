# Модуль 06, занятие 03 — размещение Pod и PodDisruptionBudget (теория)

22 декабря 2026 · локальный кластер `kind-queue-lab`, namespace `lab` · действия в кластере не выполнялись

## Цель и ожидаемый результат

Разобрать по просьбе ученика теоретическую часть пункта 7: чем отличаются `nodeSelector`, affinity/anti-affinity, taints/tolerations и `topologySpreadConstraints`, как они влияют на планирование, и почему `PodDisruptionBudget` не управляет RollingUpdate. Практические действия с двумя worker-нодами, PDB и добровольным вытеснением отложены.

## Что сделали

| Что разобрали | Вывод |
| --- | --- |
| Текущее состояние | API имеет 2 реплики, обе на `queue-lab-worker`; control-plane имеет taint `node-role.kubernetes.io/control-plane:NoSchedule`; второй worker-ноды нет. |
| Как scheduler выбирает ноду | Сначала отсеивает неподходящие ноды, затем оценивает оставшиеся. Если подходящих нет, Pod остаётся `Pending`, причина видна в событиях. Уже запущенный Pod сам не перемещается. |
| `nodeSelector` | Жёсткий выбор по меткам ноды. Не выражает «кроме этой ноды», не умеет распределять и не поддерживает предпочтения. |
| node affinity | `required` — жёсткое условие, `preferred` — вес предпочтения. Операторы `In`, `NotIn`, `Exists` и другие. Выбор двух worker-нод не означает распределение между ними. |
| pod affinity/anti-affinity | Учитывает метки других Pod и `topologyKey`. `required` anti-affinity запрещает совместное размещение; `preferred` разрешает его при нехватке вариантов. |
| taints/tolerations | Taint на ноде отталкивает Pod; toleration разрешает его разместить, но не притягивает. `NoSchedule` влияет на новые Pod, `NoExecute` также вытесняет уже запущенные. |
| `topologySpreadConstraints` | Следит за разницей числа Pod между доменами (`maxSkew`). В отличие от жёсткой anti-affinity, разрешает несколько Pod в одном домене, если перекос не превышает `maxSkew`. |
| PDB | Ограничивает добровольные вытеснения через Eviction API: `drain`, обслуживание ноды, autoscaler. Не влияет на RollingUpdate, масштабирование Deployment и прямое удаление Pod; не защищает от отказа ноды. |

## Модель

- Scheduler: фильтрация по `requests`, меткам, affinity, taints, topology и другим ограничениям, затем оценка и выбор ноды. Лимиты `limits` не блокируют планирование, но влияют на throttling CPU и OOM при превышении памяти.
- `nodeSelector`:
  ```yaml
  nodeSelector:
    kubernetes.io/hostname: queue-lab-worker
  ```
  При отсутствии метки Pod получит `FailedScheduling` с сообщением о несоответствии node selector.
- node affinity, например выбор двух worker-нод:
  ```yaml
  affinity:
    nodeAffinity:
      requiredDuringSchedulingIgnoredDuringExecution:
        nodeSelectorTerms:
          - matchExpressions:
              - key: kubernetes.io/hostname
                operator: In
                values: [queue-lab-worker, queue-lab-worker2]
  ```
- required anti-affinity для API:
  ```yaml
  affinity:
    podAntiAffinity:
      requiredDuringSchedulingIgnoredDuringExecution:
        - labelSelector:
            matchLabels:
              app: queue
              component: api
          topologyKey: kubernetes.io/hostname
  ```
- toleration для taint control-plane:
  ```yaml
  tolerations:
    - key: node-role.kubernetes.io/control-plane
      operator: Exists
      effect: NoSchedule
  ```
- `topologySpreadConstraints`:
  ```yaml
  topologySpreadConstraints:
    - maxSkew: 1
      topologyKey: kubernetes.io/hostname
      whenUnsatisfiable: DoNotSchedule
      labelSelector:
        matchLabels:
          app: queue
          component: api
  ```
- PDB для двух реплик API:
  ```yaml
  apiVersion: policy/v1
  kind: PodDisruptionBudget
  metadata:
    name: api
    namespace: lab
  spec:
    minAvailable: 1
    selector:
      matchLabels:
        app: queue
        component: api
  ```

`minAvailable: 1` при двух репликах разрешает вытеснение одного Pod и блокирует второе, пока не появится здоровая замена. `minAvailable: 2` заблокирует любое добровольное вытеснение. PDB считает готовые Pod, не создаёт замену и не реагирует на аварийное завершение или потерю ноды.

RollingUpdate управляется Deployment controller: он сам создаёт и удаляет Pod по `maxSurge`/`maxUnavailable`, не вызывая Eviction API. Поэтому PDB не останавливает смену тега и не заменяет правильную стратегию, readiness-пробы и распределение реплик. На добровольное вытеснение PDB действует только тогда, когда клиент использует Eviction API, например `kubectl drain`.

## Самостоятельная проверка

Практическая часть пункта 7 не выполнялась по просьбе ученика: кластер не пересоздавался, вторая worker-нода не добавлялась, PDB и вытеснение не проверялись. Пункт остаётся открытым. Для проверки понимания предложены модельные ситуации: required anti-affinity при rollout с `maxSurge: 1` и поведение PDB при `drain`.

## Завершение

- Кластер не изменялся; данные и работающие Pod остались в прежнем состоянии.
- Следующий шаг — разобрать ответы ученика на модельные ситуации.
- Практическая часть пункта 7 отложена: для неё нужны две worker-ноды и отдельное решение о пересоздании кластера.

## Новые команды

В этом занятии команды не выполнялись: разбор был только теоретическим.
