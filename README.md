# Общие утилитные пакеты OverSpace

Модуль `git.overspace/utils` содержит общие утилитные пакеты проекта OverSpace:

1. [log](./log/README.md) — интерфейс журналирования.
2. [lifecycle](./lifecycle/README.md) — контракты и координатор остановки компонентов.
3. [config](./config/README.md) — форматонезависимое преобразование и файловое хранение конфигурации.

Лицензия модуля: [GNU LGPL v3.0](./LICENSE) с дополнениями принятыми в проекте [yggdrasil-go](https://github.com/yggdrasil-network/yggdrasil-go/blob/develop/LICENSE).

## Проверка

Из корня репозитория:

```sh
go test -race ./...
go vet ./...
```

Для измерения покрытия добавьте к `go test` флаг `-cover`.

## GitHub Actions

[Workflow проверки](./.github/workflows/test.yml) запускает тесты с race detector и `go vet` при каждом push в `develop`, при создании, обновлении или повторном открытии pull request, при push тега `v*` и вручную через Actions → Run workflow. Версия Go берётся из [go.mod](./go.mod).
