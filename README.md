# Общие утилитные пакеты OverSpace

Модуль `git.overspace/utils` содержит общие утилитные пакеты проекта OverSpace:

1. [log](./log/README.md) — интерфейс журналирования.
2. [lifecycle](./lifecycle/README.md) — контракты и координатор остановки компонентов.
3. [config](./config/README.md) — форматонезависимое преобразование и файловое хранение конфигурации.

## Проверка

Из корня репозитория:

```sh
go test -race ./...
go vet ./...
```

Результаты измерения покрытия и непокрытые ветви описаны в [COVERAGE.md](./COVERAGE.md).

## GitHub Actions

[Workflow проверки](./.github/workflows/test.yml) запускает тесты с race detector и `go vet` при каждом push в `develop`, при создании, обновлении или повторном открытии pull request, при push тега `v*` и вручную через Actions → Run workflow. Версия Go берётся из [go.mod](./go.mod).
