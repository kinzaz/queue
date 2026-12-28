# Модуль 09, занятие 01 — GitHub Actions и runner

27 декабря 2026 · локальный проект, remote `origin` в GitHub; GitHub Actions ещё не настроен

## Цель и прогноз

Первый открытый пункт модуля 09 после выбора ученика: проверить существующий репозиторий GitHub, его видимость, доступность Actions и hosted runner, затем разобрать pull request, защиту ветки или ограничения тарифа, workflow, job, `needs`, события запуска, cache и artifacts. Ожидаемый результат — понимать, где будет исполняться CI, кто может менять основную ветку и какие проверки доступны внешним веткам, прежде чем писать workflow.

Ученик явно попросил перейти к модулю 09 до самостоятельного зачёта модуля 08. Общий план оставляет модуль 08 открытым.

## Что сделали

| Команда или изменение | Что наблюдали | Как это объяснить |
| --- | --- | --- |
| Сверка локального проекта | Агент проверил без вывода секретов: remote `origin` указывает на GitHub, текущая ветка `master`; `gh`, локальный `gitlab-runner` и `.gitlab-ci.yml` не найдены. | Существующий GitHub позволит не переносить репозиторий. Для Actions нужен workflow и доступный hosted runner, который проверим в настройках проекта. |
| Выбор платформы CI | Ученик спросил, почему план требует GitLab, если код уже находится на GitHub. Агент сверил документацию: GitHub Actions поддерживает jobs/needs, hosted runners и GHCR; для приватных репозиториев hosted runners расходуют включённый лимит и возможны дополнительные начисления. GitHub protected branches/rulesets в приватных репозиториях доступны на Pro/Team/Enterprise, а GitLab protected branches указаны для Free. | GitHub технически подходит для целей курса. Источники: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax, https://docs.github.com/en/actions/concepts/billing-and-usage, https://docs.github.com/en/actions/tutorials/publish-packages/publish-docker-images, https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches, https://docs.gitlab.com/user/project/repository/branches/protected/. |
| Изменение плана по выбору ученика | Ученик подтвердил переход на GitHub. Агент обновил модуль 09, дальнейшую цепочку GitOps и переноса на GitHub Actions/PR; основная цель Selectel Registry сохранена, GHCR допустим для первого прогона. | GitLab-проект и перенос репозитория не требуются. Модуль 09 остаётся открытым до практической проверки; расходы CI пока не возникали. |
| Видимость учебного проекта | Ученик выбрал публичный GitHub-репозиторий. Фактическая настройка существующего `origin` пока не проверена и не менялась. | Сначала читаем видимость в GitHub; если репозиторий сейчас приватный, перед публикацией проверим содержимое отслеживаемых файлов и историю на секреты. |

## Новые команды

Пока ученику не предложены.

## Первое задание

Открыть существующий репозиторий в GitHub и только прочитать: его видимость `Public`/`Private` у названия и список доступных GitHub-hosted runners через вкладку **Actions → Management → Runners**. Ожидаем увидеть, доступен ли стандартный Linux runner для будущего `runs-on: ubuntu-latest`. Просмотр не меняет репозиторий и не расходует compute minutes; задания CI пока не запускаются. Не присылать URL репозитория, токены или настройки Secrets. Путь сверен с https://docs.github.com/en/actions/how-tos/manage-runners/github-hosted-runners/use-github-hosted-runners.

## Разбор сбоя

Пока нет.

## Самостоятельная проверка

Первый пункт ещё не выполнен: видимость и настройки существующего GitHub-репозитория, Actions и runner не проверены.

## Завершение

- Состояние кластера и репозитория не менялось на этом занятии. Облачные задания CI не запускались.
- Следующий шаг: проверить, имеет ли существующий GitHub-репозиторий выбранную публичную видимость, и доступен ли hosted runner; не выводить токены или URL репозитория.
