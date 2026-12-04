# Общие утилитные пакеты OverSpace

Модуль `git.overspace/utils` содержит общие утилитные пакеты проекта OverSpace:

1. [log](./log/README.md) — интерфейс журналирования.
2. [lifecycle](./lifecycle/README.md) — контракты и координатор остановки компонентов.

## Проверка

Из корня репозитория:

```sh
go test -race ./...
go vet ./...
```

## GitHub Actions

[Workflow проверки](./.github/workflows/test.yml) запускает тесты с race detector и `go vet` при каждом push в `develop`, при создании, обновлении или повторном открытии pull request, при push тега `v*` и вручную через Actions → Run workflow. Версия Go берётся из [go.mod](./go.mod).
