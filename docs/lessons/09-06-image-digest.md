# Модуль 09, занятие 06 — digest опубликованного образа

29 декабря 2026 · Selectel Container Registry `queue-lab` · merge-коммит `4eedc6d77cad59282a9ecb986f5b4530384336d7`

## Цель и прогноз

Первый незакрытый пункт модуля 09: получить digest из реестра, связать его с коммитом и отчётами CI, скачать именно эту версию в чистой среде и проверить доступ без расширения роли. Первый небольшой шаг — найти в интерфейсе Selectel тег backend, равный SHA merge-коммита, и соответствующий ему digest. Ожидается, что тег указывает на конкретный digest опубликованного multi-platform образа.

## Что сделали

| Команда или изменение | Что наблюдали | Как это объяснить |
| --- | --- | --- |
| Переход к пункту о digest | Ученик подтвердил отдельный токен `read-images` с правом только на чтение `queue-lab`; пункт публикации отмечен в чеклисте. | Теперь проверяем идентичность опубликованного содержимого и способ скачать его. |
| Просмотр backend в Selectel | Ученик увидел `sha256:0265a1a6aedafd6fc2c9f53a6e6bed3266a39fb6991761a288923af32bcac1a7` и `sha256:3c7028c1c7068e76a608c8dbd6bc99589b334243bf9b27dfe75deb6cdc14b866`. Агент сверил оба значения с интерфейсом Selectel и логом `publish`: это digest отдельных платформенных manifests. | Общий digest manifest list для тега в этой таблице не показан; его запросим у реестра через Docker Buildx. |
| Вход в реестр | Ученик выполнил `docker login cr.selcloud.ru` с учётными данными токена `read-images` и получил `Login Succeeded`; значения не передавались. | Токен только для чтения пригоден для доступа к приватному реестру. Следующий шаг — прочитать общий digest тега. |
| Скачивание backend по digest | Ученик выполнил `docker pull cr.selcloud.ru/queue-lab/queue-backend@sha256:5629b640347ce8635aaa255dea8cba841f0cc56142bd78ff0b94356c6faaa63a`; Docker скачал слои и подтвердил тот же `Digest:`. | Опубликованный backend доступен по неизменяемому адресу с `read-images`. Следующий шаг — получить общий digest web, затем проверка в чистой среде и отказ без доступа. |
| Digest web | Ученик запросил тег web для merge-коммита `4eedc6d77cad59282a9ecb986f5b4530384336d7`. OCI index имеет общий digest `sha256:4924ed72d09c866d6ca9ea8e59f4574d9f645719ae2a1c9e0d695e1a68bfb6b8`; платформы `linux/amd64` (`sha256:35f566de49e1a925db9509206970ae09b0df48b2362113136e5b59db74e16412`) и `linux/arm64` (`sha256:f76c0e5ee18da15dcff4ae5f998d7a4ed1b4c27348653d7a217182572e21c7fb`). | Тег web связан с тем же коммитом и успешным CI run `52550650928`; это digest реестра, а не digest GitHub artifact. |
| Отказ без токена | Ученик выполнил прямой HTTP GET manifest через `curl` без учётных данных и получил `HTTP/2 401`. | Приватный реестр требует авторизации. На Mac, отдельно от GitHub runner, скачивание backend по digest с токеном `read-images` ранее прошло без административных прав. Пункт о digest и доступе закрыт. |

## Новые команды и настройки

Тег commit SHA — имя ссылки на образ; digest вида `sha256:...` вычисляется по содержимому manifest или index. Digest образа нельзя путать с digest артефакта GitHub Actions `release-oci`: тот описывает архив передачи между jobs.

Новая команда `docker login cr.selcloud.ru` открывает вход в Selectel Container Registry. `docker login` запрашивает отдельно username и password токена `read-images`; `cr.selcloud.ru` — адрес реестра. Ожидается `Login Succeeded`. Команда не меняет образы, БД или кластер, но сохраняет учётные данные локально в конфигурации Docker или её credential store. Пароль не вставлять в командную строку, вывод или конспект. [Документация Selectel](https://docs.selectel.ru/craas/images/use-docker/).

Следующая после входа команда `docker buildx imagetools inspect cr.selcloud.ru/queue-lab/queue-backend:4eedc6d77cad59282a9ecb986f5b4530384336d7` читает из удалённого реестра общий digest manifest list и digest платформенных manifests без скачивания слоёв образа. `docker` запускает CLI, `buildx imagetools inspect` запрашивает сведения об опубликованном образе, последний аргумент задаёт точный адрес реестра, репозиторий и тег merge-коммита. Ожидаются строки `Digest:` и `Manifests:` с `linux/amd64` и `linux/arm64`. Команда не меняет образы, БД или кластер; запрашивает метаданные приватного реестра и создаёт минимальный сетевой трафик. [Документация Docker](https://docs.docker.com/reference/cli/docker/buildx/imagetools/inspect/).

`docker pull cr.selcloud.ru/queue-lab/queue-backend@sha256:5629b640347ce8635aaa255dea8cba841f0cc56142bd78ff0b94356c6faaa63a` — уже знакомый `pull`, но ссылка использует `@sha256` вместо изменяемого тега. Он скачивает подходящую архитектуру в локальное хранилище Docker и не меняет реестр. Наблюдаемый `Digest:` совпал с запрошенным общим digest index.

Проверка приватности без учётных данных: `curl -i --max-time 10 -H 'Accept: application/vnd.oci.image.index.v1+json' 'https://cr.selcloud.ru/v2/queue-lab/queue-backend/manifests/sha256:5629b640347ce8635aaa255dea8cba841f0cc56142bd78ff0b94356c6faaa63a'`. `curl` делает HTTP GET напрямую, не читая сохранённый вход Docker; `-i` показывает статус и заголовки, `--max-time 10` ограничивает ожидание десятью секундами, `-H` объявляет тип ожидаемого OCI index. URL содержит путь API реестра `/v2/<repository>/manifests/<digest>`. Ожидается `401 Unauthorized` и заголовок `WWW-Authenticate` с требованием `pull`. Команда не меняет образы, БД, кластер и локальные файлы, создаёт лишь небольшой сетевой запрос. Основание: [спецификация Distribution API](https://distribution.github.io/distribution/spec/api/).

## Разбор сбоя

`docker buildx imagetools inspect cr.selcloud.ru/queue-lab/queue-backend:4eedc6d77cad59282a9ecb986f5b4530384336d7` вернул `405 Method Not Allowed` на `GET /v2/queue-lab/queue-backend/manifests/<tag>`. Это ответ реестра на чтение manifest по тегу, а не ошибка синтаксиса команды. Причина пока не установлена: успешный `docker login` подтверждает аутентификацию, но не чтение именно этого manifest. Следующая проверка — обычный `docker pull` того же тега. Если он также не сработает, опубликованный тег нельзя считать пригодным для запуска Kubernetes и придётся исследовать формат/состояние публикации.

Ученик выполнил `docker pull` того же тега. Docker получил тот же HTTP 405 на `GET /v2/queue-lab/queue-backend/manifests/<tag>`. Следовательно, зелёный `publish` доказал успешную запись, но опубликованный тег пока не пригоден для скачивания. Следующая диагностическая проверка — запрос одного платформенного manifest непосредственно по digest, чтобы различить проблему тега/index и проблему чтения manifests вообще. Пункт о digest и скачивании остаётся незакрытым.

Запрос платформенного manifest `sha256:0265a1a6aedafd6fc2c9f53a6e6bed3266a39fb6991761a288923af32bcac1a7` через `docker buildx imagetools inspect` также вернул HTTP 405. Агент проверил этот URL без учётных данных: реестр корректно отвечает HTTP 401 с требованием `repository:queue-lab/queue-backend:pull`. В панели Selectel видны два платформенных manifests, но тег/index в таблице не показан. Причина HTTP 405 пока не доказана: возможна проблема прав токена или формата публикации. Следующий тест должен различить эти версии без раскрытия токенов.

Ученик отменил проверку с CI-токеном: повторный `docker buildx imagetools inspect` с тем же `read-images` успешно прочитал тег. MediaType — `application/vnd.oci.image.index.v1+json`, общий digest — `sha256:5629b640347ce8635aaa255dea8cba841f0cc56142bd78ff0b94356c6faaa63a`. В index указаны `linux/amd64` (`sha256:0265a1a6aedafd6fc2c9f53a6e6bed3266a39fb6991761a288923af32bcac1a7`) и `linux/arm64` (`sha256:3c7028c1c7068e76a608c8dbd6bc99589b334243bf9b27dfe75deb6cdc14b866`). Прежний HTTP 405 не воспроизводится этим запросом; причина не установлена. CI-токен локально не использовали. Для уверенности в скачивании нужен отдельный повторный `docker pull` по общему digest.

Новая команда `docker pull cr.selcloud.ru/queue-lab/queue-backend:4eedc6d77cad59282a9ecb986f5b4530384336d7` просит Docker скачать образ по тегу из приватного Selectel Registry. `pull` скачивает manifest и слои подходящей архитектуры в локальное хранилище Docker. Ожидается либо успешная загрузка с digest, либо диагностическая ошибка; команда не меняет образы в реестре, БД или кластер. Она занимает место на диске и создаёт входящий сетевой трафик; внешний трафик из реестра может тарифицироваться. [Инструкция Selectel](https://docs.selectel.ru/craas/images/pull-image/).

## Самостоятельная проверка

Ученик нашёл общие digest обоих OCI indices, скачал backend именно по digest на независимом от сборщика клиенте с токеном только для чтения и получил HTTP 401 при запросе без токена. Пункт о digest и доступе закрыт.

## Завершение

Первый незакрытый пункт — сохранять два digest в артефакте CI и повторно тестировать готовые образы.
