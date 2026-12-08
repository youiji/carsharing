-- Откат начальной версии удаляет таблицы приложения вместе с их данными.
-- Расширение citext может использоваться другими объектами базы.
DROP TABLE maintenance_logs, rentals, cars, users, tariffs;
