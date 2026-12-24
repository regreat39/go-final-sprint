# Планировщик задач

Веб-приложение для управления задачами.

## Задания со звездочкой

- TODO_PORT;
- TODO_DBFILE;
- Реализована аутентификация. 

## Запуск локально

```powershell
go run .
```

Адрес в браузере: http://localhost:7540/

Переменные окружения:
- `TODO_PORT` — порт (по умолчанию `7540`);
- `TODO_DBFILE` — путь к БД (по умолчанию `scheduler.db`);
- `TODO_PASSWORD` — пароль; если задан, вход через http://localhost:7540/login.html

Пример:

```powershell
$env:TODO_PASSWORD = "12345"
go run .
```

## Запуск тестов

Сервер должен быть запущен!

```powershell
go test ./tests
```
