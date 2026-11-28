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
