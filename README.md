# Log Records Linter

Кастомный линтер для Go, совместимый с `golangci-lint`. Проверяет лог-записи (`log/slog`, `go.uber.org/zap`) на соответствие стандартам:

1. Сообщения начинаются со строчной буквы.
2. Только английский язык.
3. Отсутствие спецсимволов и эмодзи.
4. Отсутствие чувствительных данных (пароли, токены и т.д.).

## Инструкция по сборке и запуску

### Локальный запуск

Для быстрой проверки файлов без сборки плагина:
```bash
go run ./cmd/loglint ./...
```

### Интеграция с golangci-lint

Линтер интегрируется с помощью системы модульных плагинов.

1. Создайте в вашем целевом проекте файл `.custom-gcl.yml` на основе `.custom-gcl.yml.example`:

```yml
version: v1.56.2
name: custom-gcl
destination: ./
plugins:
  - module: 'github.com/tarvarrs/log-records-linter'
    # Укажите нужную версию (тег) в релизе:
    version: v1.0.0 
```

2. Соберите бинарник:

```bash
golangci-lint custom
```

3. Включите плагин в `.golangci.yml`:

```yml
linters-settings:
  custom:
    loglint:
      type: "module"
      description: "Check logs standards"

linters:
  enable:
    - loglint
```

4. Запустите проверку:

```bash
./custom-gcl run ./...
```

## Использование LLM

При выполнении задания были задействованы LLM для внедрения best practices и код ревью, а также траблшутинга в тех местах, где официальных гайдов и технической документации оказалось недостаточно.
