# GitHub Activity Monitor

Микро-сервис для мониторинга активности репозиториев. Демонстрирует взаимодействие Go и Python через STDIN/STDOUT.

## Архитектура

1. **Fetcher (Go):** Параллельно опрашивает GitHub API, обрабатывает ошибки, выводит JSON в stdout.
2. **Analyzer (Python):** Читает JSON из stdin, анализирует даты, формирует цветной отчет.

## Требования

- Go 1.20+
- Python 3.8+
- Make (опционально)

## Запуск

```bash
# Сборка и запуск через Make
make run

# Или вручную
go build -o fetcher ./cmd/fetcher
./fetcher имя-пользователя/имя-репозитория | python3 scripts/analyzer.py 

# Пример: ./fetcher golang/go | python3 scripts/analyzer.py 
