# Модуль 09, занятие 05 — приватный реестр образов

28 декабря 2026 · ветка `ci-runner-check`

## Цель и прогноз

Первый незакрытый пункт модуля 09: после проверок публиковать `queue-backend` и `queue-web` из `master` в приватный Container Registry с тегом по commit SHA. Отдельно настроить право CI на push и право кластера на pull. Сначала выясняем доступность реестра Selectel и его адрес; затем подготовим workflow и GitHub Secrets. Ожидаемый результат первого шага — известное имя реестра и понимание, где будут храниться образы.

## Что сделали

| Команда или изменение | Что наблюдали | Как это объяснить |
| --- | --- | --- |
| Переход от Trivy/SBOM | По выбору ученика блокировку CI по уязвимостям не включаем. `pgx v5.8.0` найден в SBOM backend, сканы остаются информационными. | В плане отмечено изменение учебного объёма пункта 4; следующий пункт — публикация образов. |
| Проверка документации Selectel | Адрес образа имеет вид `cr.selcloud.ru/<registry>/<image>:<tag>`. Токены можно ограничить одним реестром, правами чтения либо записи и чтения, а также сроком действия. | Для CI нужен токен записи, для будущего кластера — отдельный токен только чтения. Секреты не помещаем в репозиторий. |
| Наличие реестра | Ученик проверил нужный проект в панели Selectel: список реестров пуст, создать реестр можно. | Следующий небольшой шаг — создать один учебный приватный реестр и сообщить только его имя/URI. |
| Создание реестра | Ученик создал `queue-lab`; URI — `cr.selcloud.ru/queue-lab`. | Идентификатор реестра в панели не входит в путь образа. Публикуемые имена будут `cr.selcloud.ru/queue-lab/queue-backend:<SHA>` и `cr.selcloud.ru/queue-lab/queue-web:<SHA>`. |
| Токен для CI | Ученик подтвердил создание токена `queue-ci-push` для учебного реестра. Значения не передавались в чат. | Следующий шаг — хранить username/password как GitHub Actions environment secrets; workflow публикации будет доступен только из `master`. |
| GitHub environment | Ученик подтвердил, что `registry-publish` ограничен веткой `master` и оба секрета добавлены. Значения не передавались в чат. | Условия доступа подготовлены для отдельного job `publish`. |
| Подготовка workflow | В `ci.yml` добавлен запуск на push в `master`, проверка читаемости OCI-архивов, сохранение архивов только после успешных проверок в `master` и отдельный `publish` с environment `registry-publish`. Ruby успешно разобрал YAML, `git diff --check` ошибок не нашёл. Коммит `87a81a8` отправлен в учебный PR. | На PR job `publish` пропускается, секреты environment не требуются. Публикация ещё не выполнялась. |
| Проверка PR | Агент открыл run `52546511838`: `images` успешен, шаг `Check OCI archives for registry copy` выполнился; `publish` пропущен. GitHub сообщает 7 успешных checks, 1 skipped, конфликтов с `master` нет. | Перед публикацией осталось включить изменения в `master`; отдельный push в `master` запустит проверки и затем `publish`. |

## Новые команды и настройки

Новых команд ученику пока не предложено. Реестр и токен созданы в панели Selectel. Хранение образов и исходящий внешний трафик оплачиваются по модели Selectel. GitHub environment `registry-publish` ограничен веткой `master`; секреты `SELECTEL_REGISTRY_USERNAME` и `SELECTEL_REGISTRY_PASSWORD` доступны только job, который явно ссылается на environment. Источники: https://docs.selectel.ru/craas/quickstart/, https://docs.selectel.ru/craas/tokens/generate-token/, https://docs.selectel.ru/craas/about/payment/, https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments, https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets.

Новые команды в подготовленном workflow: `sudo apt-get update -qq` обновляет индекс пакетов временного GitHub runner (`-qq` уменьшает вывод), `sudo apt-get install -y skopeo` устанавливает утилиту копирования образов из системного репозитория (`-y` подтверждает установку). На локальный Mac, БД и кластер это не влияет; добавляет время runner. `skopeo inspect --raw "oci-archive:$RUNNER_TEMP/backend.oci.tar" > /dev/null` проверяет, что архив читается как OCI: `--raw` берёт исходный manifest, `oci-archive:` выбирает файл, `> /dev/null` отбрасывает вывод, но ошибка остановит job. Аналогично для web. `test -s` проверяет существование и ненулевой размер каждого архива. `skopeo copy --all` переносит все архитектуры и индекс из архива в `docker://cr.selcloud.ru/queue-lab/...:$GITHUB_SHA`; `GITHUB_SHA` — commit основной ветки. Эти команды в job `publish` загрузят два образа в платный приватный реестр; до запуска из `master` этого не произойдёт. Источники: https://github.com/podman-container-tools/skopeo/blob/main/docs/skopeo-copy.1.md, https://github.com/containers/image/blob/main/docs/containers-auth.json.5.md.

Новые настройки: `on.push.branches: master` запускает те же проверки после попадания коммита в основную ветку; `if` на upload и job `publish` не выполняет публикацию из PR. `needs` ждёт успешных `images` и `scan-dependencies`; первый уже зависит от остальных проверок. `actions/upload-artifact@v4` переносит два OCI-архива из job `images` в job `publish` через `actions/download-artifact@v4`; срок хранения промежуточного артефакта — один день. `docker/login-action@v3` пишет учётные данные из secrets во временную конфигурацию Docker на runner; `skopeo` умеет читать Docker config. `permissions: contents: read` не расширяет права `GITHUB_TOKEN` и не выдаёт сборщику доступ к MKS. Публикацию и стоимость нужно проверить после успешного PR и попадания изменения в `master`.

Граница проверки: multi-platform OCI-архивы проверяются на наличие обеих архитектур и читаемость, а функциональный запуск и Trivy относятся к отдельно загруженным на runner вариантам `linux/amd64` из того же исходного коммита. Тождество слоёв этих двух сборок пока не доказано; в дальнейшем проверим опубликованный digest и запуск скачанного образа.

Пояснение по вопросу ученика: `backend.oci.tar` и `web.oci.tar` сначала создаются в job `images` на временном runner. GitHub Actions artifact `release-oci` нужен как транспорт между job `images` и `publish`, потому что у них разные временные машины и файловые системы; срок хранения — один день. Job `publish` скачивает архивы и с помощью `skopeo copy --all` загружает их содержимое в Container Registry как два OCI-образа с manifest/index и слоями, по адресам `cr.selcloud.ru/queue-lab/queue-backend:<SHA>` и `.../queue-web:<SHA>`. В реестре получается не ZIP-артефакт GitHub, а стандартные образы, которые потом сможет скачать Kubernetes. SBOM-артефакт `image-sboms` — отдельная опись компонентов, он в реестр этим шагом не отправляется. Пока PR не попадёт в `master`, upload `release-oci` и job `publish` не выполняются.

Дополнительное объяснение: OCI-образ — набор связанных объектов: слои файловой системы, конфигурация (например, архитектура и команда запуска), manifest с digest слоёв и конфигурации, а для нескольких архитектур — index со ссылками на manifests `linux/amd64` и `linux/arm64`. Архив `backend.oci.tar` уже содержит эти объекты в формате OCI; это не исходники и не файл, который нужно «собрать в образ» второй раз. `skopeo copy --all` читает OCI-архив как источник и загружает необходимые blobs и manifests через API реестра. `--all` сохраняет обе платформы, а адрес `docker://cr.selcloud.ru/queue-lab/queue-backend:$GITHUB_SHA` выбирает репозиторий и тег назначения. Реестр хранит данные образа и связывает тег с итоговым manifest/index. Тег commit SHA — читаемая ссылка, digest manifest — идентификатор содержимого. Позднее Kubernetes по адресу с тегом или digest получает index, выбирает manifest для архитектуры узла и скачивает нужные слои. При копировании формат manifest может быть согласован с реестром, поэтому тождество digest исходного архива и опубликованного образа надо проверить отдельно; это следующий пункт плана.

## Разбор сбоя

Пока нет.

## Самостоятельная проверка

Container Registry доступен; учебный реестр, CI-токен и environment secrets созданы. PR CI проверен: шаг чтения архивов выполнен, `publish` пропущен. Следующий шаг — включить проверенные изменения в `master` и наблюдать реальную публикацию. Токены и их значения в чат не присылать.

## Завершение

Первый незакрытый пункт — публикация двух образов из основной ветки в приватный реестр с тегом commit SHA и раздельными правами push/pull.
