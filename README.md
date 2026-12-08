# Сервис каршеринга

## Запуск через Docker Compose

Из корня проекта создайте локальный файл `backend/.env` для Compose. Следующая команда для macOS и Linux создаёт случайные значения и завершится ошибкой, если файл уже существует. Если `backend/.env` уже есть, не перезаписывайте его: проверьте, что в нём заданы обе переменные `POSTGRES_PASSWORD` и `JWT_SECRET`.

```sh
(set -C; umask 077; printf 'POSTGRES_PASSWORD=%s\nJWT_SECRET=%s\n' "$(openssl rand -hex 24)" "$(openssl rand -hex 32)" > backend/.env)
docker compose --env-file backend/.env up --build -d --wait
```

Сервис доступен по адресу [http://localhost:8080](http://localhost:8080). На странице [Swagger UI](http://localhost:8080/swagger/) можно выполнить запросы к этому же серверу. Получите поле `token` через `POST /api/auth/login` и вставьте его в **Authorize**. Спецификация и файлы Swagger UI поставляются с приложением. Для другого порта задайте `APP_PORT` в `backend/.env`.

Compose запускает PostgreSQL 16, применяет SQL-миграции, загружает демонстрационные данные в пустую БД и затем запускает Go-сервер с шаблонами и статическими файлами. Именованный том сохраняет записи между запусками.

```sh
docker compose --env-file backend/.env ps -a
docker compose --env-file backend/.env logs migrate
docker compose --env-file backend/.env logs seed-demo-data
docker compose --env-file backend/.env logs -f app
docker compose --env-file backend/.env down
```

HTTP-журнал содержит метод, шаблон маршрута, статус ответа и длительность в миллисекундах. Секреты подключения для Compose берутся из `backend/.env`. При обычном запуске Go-сервер читает `DATABASE_URL` и `JWT_SECRET` из окружения процесса.

## Демонстрационные данные

Compose автоматически загружает [seed.sql](db/seed.sql) при первом запуске, если все прикладные таблицы пусты. Он содержит пример автопарка, поездок и учётных записей для демонстрации. Обычный перезапуск не очищает и не перезаписывает данные.

Для ручной повторной загрузки используйте команду **только на пустой или одноразовой базе**: скрипт очищает все пять прикладных таблиц перед загрузкой.

```sh
docker compose --env-file backend/.env exec -T db psql -X -v ON_ERROR_STOP=1 -U carsharing -d carsharing < db/seed.sql
```

Для показа доступны клиент `ivan.petrov@example.com` с паролем `Client123!` и менеджер `manager1@carsharing.local` с паролем `Manager123!`. Остальные учебные учётные записи перечислены в [seed.sql](db/seed.sql).

## Миграции

Версии схемы хранятся в [db/migrations](db/migrations). Версия 1 соответствует исходной схеме проекта. Путь [db/schema.sql](db/schema.sql) сохранён как ссылка на первую миграцию. Изменения схемы добавляются новой парой файлов, например `000002_description.up.sql` и `000002_description.down.sql`.

```sh
docker compose --env-file backend/.env run --rm migrate version
docker compose --env-file backend/.env run --rm migrate up
```

При повторном применении актуальной версии команда сообщает `no change`. Откат первой версии удаляет прикладные таблицы с данными.

При переносе проекта на компьютер преподавателя будут загружены эти демонстрационные данные. Реальные записи из локальной БД в проект не входят.
