# Модуль 03, занятие 01 — архитектура Kubernetes

20 декабря 2026 · локальный стенд kind ещё не создан

## Цель и прогноз

Разобрать путь от желаемого состояния до запущенного контейнера. Определить обязанности scheduler, контроллера ReplicaSet и kubelet.

## Что сделали

| Команда или изменение | Что наблюдали | Как это объяснить |
| --- | --- | --- |
| Разбор схемы `kubectl → API server → etcd → controller → scheduler → kubelet` | Ученик верно назвал scheduler для выбора ноды и ReplicaSet как контроллер, участвующий в создании Pod. | ReplicaSet поддерживает нужное число Pod, scheduler выбирает ноду, kubelet запускает контейнер через runtime. |
| Сценарий потери одного Pod из двух | Ученик предсказал, что ReplicaSet заметит нехватку, scheduler выберет ноду, kubelet запустит замену. | Уточнение — ReplicaSet создаёт объект Pod через API. Managed Kubernetes Selectel обслуживает control plane, включая API server, etcd и контроллеры; команда управляет своими workload и их проверками. |
| `kind version`, память Docker, `df -h .` | kind v0.33.0, Docker Engine 4 109 737 984 байта (около 3.8 GiB), на диске свободно 20 GiB. | Для лаборатории выбираем одну control-plane и одну worker-ноду. Compose-стенд нужно остановить перед созданием kind, том БД сохранить. |
| `docker compose down` | Ученик сообщил о завершении остановки стенда. | Контейнеры Compose больше не должны занимать память; том `pgdata` сохраняется без `-v`. |
| `deploy/lab/kind.yaml` | Ученик создал конфигурацию с одной control-plane и одной worker-нодой. Агент проверил содержимое файла. | Kind создаст два контейнера-узла. Версию Kubernetes закрепим параметром `--image`.
| `kind create cluster --name queue-lab --image kindest/node:v1.36.1@sha256:… --config deploy/lab/kind.yaml` | Ученик сообщил об успешном выполнении. | Команда создаёт локальные узлы в Docker и контекст kubeconfig. Готовность ещё проверяем через `kubectl`.
| `kubectl config current-context`, `get nodes -o wide`, `get pods -A` | Контекст `kind-queue-lab`. Две ноды `Ready`, версия v1.36.1. Узел `queue-lab-control-plane` имеет роль `control-plane`, `queue-lab-worker` отображается с `ROLES <none>`. Системные Pod в `kube-system` и `local-path-storage` запущены без рестартов. | `<none>` в колонке ROLES означает отсутствие специальной метки роли у worker, а не отсутствие функций узла. В kind видны компоненты control plane, в Selectel ими управляет провайдер. |
| `kubectl api-resources`, `kubectl explain pod.spec.containers` | В списке есть `pods` v1 с namespace, `deployments` apps/v1 с namespace, `namespaces` v1 без namespace. `explain` показывает поле `containers <[]Container>` в Pod v1 и необходимость хотя бы одного контейнера. | Таблица API различает ресурс, его группу/версию, область действия и Kind. `explain` читает схему поля из API. |
| `kubectl create namespace lab`, `kubectl get namespace lab -o yaml` | Namespace создан, `apiVersion: v1`, `kind: Namespace`, `metadata.name: lab`, `status.phase: Active`. В ответе также есть UID, resourceVersion, timestamp и `spec.finalizers`. | API server заполнил служебные поля и текущий статус. YAML разделяет тип объекта, его идентичность, желаемые настройки и наблюдаемое состояние. |
| Самостоятельный разбор `spec` и `status` | Ученик верно поместил имя запрошенного образа в `spec`. После пояснения правильно выбрал события Pod как первый источник при `ImagePullBackOff`. | Логов программы может не быть, если образ не скачался и контейнер не запустился. |
| `deploy/lab/pod.yaml` | Ученик сохранил YAML Pod `hello` в namespace `lab` с контейнером `nginx:1.30-alpine` и `containerPort: 80`. Агент проверил файл. | Описание пока находится только в репозитории; `containerPort` не публикует порт на хосте. |
| `kubectl apply --dry-run=server -f deploy/lab/pod.yaml` | API ответил `pod/hello created (server dry run)`. | Это результат проверки создания, а не сохранённый Pod. Ученик попросил сразу применить YAML и пропустить промежуточные `get` и `diff`; отметку пункта до необходимых наблюдений не ставим. |
| `kubectl apply -f deploy/lab/pod.yaml`, `kubectl -n lab get pod hello -o wide` | Pod создан, `1/1 Running`, нода `queue-lab-worker`, IP `10.244.1.2`, перезапусков 0. | API сохранил объект, scheduler назначил worker-ноду, kubelet запустил контейнер. |
| `kubectl -n lab describe pod hello` | Образ `nginx:1.30-alpine`. События: Scheduled на `queue-lab-worker`, Pulling, Pulled за 13.866s, Created, Started. | Scheduler выбрал ноду; kubelet выполнил загрузку и запуск контейнера. |
| `kubectl -n lab delete pod hello`, `kubectl -n lab get pods` | Pod удалён, `No resources found in lab namespace`. | У одиночного Pod нет контроллера, который создавал бы замену. |
| `deploy/lab/deployment.yaml` | Ученик сохранил YAML Deployment на две копии с совпадающими `selector.matchLabels` и `template.metadata.labels`. | Внешний `spec` описывает Deployment, `template.spec` описывает будущий Pod. Метки внутри `template.metadata` станут метками каждого созданного Pod. |
| `kubectl apply` и `get deployment,replicaset,pods -o wide` | Один Deployment `hello` с `READY 2/2`, один ReplicaSet `hello-779795fbdc` с `DESIRED 2`, два Pod `Running` на `queue-lab-worker`. | Число 2 относится к копиям Pod, а не к количеству Deployment или ReplicaSet. Все Pod размещены на единственной worker-ноде.
| Чтение `.metadata.ownerReferences` ReplicaSet и Pod | ReplicaSet указывает на `Deployment/hello`, Pod указывает на `ReplicaSet/hello-779795fbdc`. | Цепочка владельцев: Deployment → ReplicaSet → Pod. |
| Сохранение идентификаторов Pod перед удалением | Pod `hello-779795fbdc-44dh8`, UID `028503fd-78c8-4b41-b0d6-cf796b915612`, IP `10.244.1.3`. | Имя, UID и IP послужат исходными значениями при проверке новой копии. |
| `kubectl -n lab get pods -w`, удаление одной копии | Старый `44dh8` перешёл в Terminating и Completed. Новый `hello-779795fbdc-g4745` прошёл Pending → ContainerCreating → Running. | ReplicaSet обнаружил нехватку одной копии и создал замену. UID и IP нового Pod ещё нужно сопоставить.
| Идентификаторы новой копии | `hello-779795fbdc-g4745`, UID `467f5245-2204-4d69-ab0e-b867c9d603b5`, IP `10.244.1.5`. | Имя, UID и IP отличаются от удалённого Pod; замена является новым объектом. |
| Неверный образ `nginx:does-not-exist` и apply Deployment | Создан новый ReplicaSet `hello-7cc566c75d` с одной неготовой копией. Старый ReplicaSet держит две готовые копии. Новый Pod `hello-7cc566c75d-lftcz` сначала в `ContainerCreating`. | Deployment начал обновление с дополнительным Pod, сохраняя прежние работающие копии. Ошибку загрузки ещё проверяем по состоянию и событиям. |
| `kubectl -n lab describe pod hello-7cc566c75d-lftcz` | `State: Waiting`, `Reason: ImagePullBackOff`. В событиях сначала `ErrImagePull` с `NotFound` для тега, затем `BackOff` и `ImagePullBackOff`. | Образ не скачан, процесс Nginx ещё не запускался. При падении запущенной программы ищем состояние завершения и логи контейнера; здесь первым источником стали события Pod. |
| Возврат `nginx:1.30-alpine` и повторный apply | Deployment `2/2`, старый рабочий ReplicaSet держит две готовые копии, ошибочный ReplicaSet уменьшен до нуля. Ошибочный Pod в момент проверки завершался. | Исправление шаблона вернуло нужное состояние. Переходный Terminating не влияет на две рабочие копии. |

## Разбор сбоя

Сбоев пока нет.

## Вопрос ученика

Почему метка Pod находится в `template.metadata.labels` и почему `spec` вложен в `spec`? `template` представляет образец Pod, его metadata и spec переходят в создаваемые Pod. Внешний spec относится к Deployment и задаёт число копий, селектор и шаблон. Ученик подтвердил, что разница стала понятна.

Почему написано 2 Deployment и ReplicaSet? В выводе по одной строке каждого типа. У Deployment `READY 2/2` означает две готовые копии из двух желаемых; у ReplicaSet `DESIRED 2`, `CURRENT 2`, `READY 2` отражают число Pod.

## Самостоятельная проверка

Первый пункт модуля 03 закрыт после объяснения учеником цепочки замены Pod и уточнения ролей компонентов.

Итоговый ответ ученика — шаблон Deployment задаёт желаемое состояние, ReplicaSet замечает нехватку копии и создаёт объект Pod. Уточнение наставника — ReplicaSet делает это через API, scheduler назначает ноду, kubelet запускает контейнер. Самостоятельная проверка модуля пройдена.

## Завершение

- Модуль 03 закрыт. В кластере `kind-queue-lab` остался учебный Deployment `hello` с двумя готовыми Pod и namespace `lab`. Следующий модуль — 04, конфигурация, тома и миграция.
