#!/bin/sh
set -eu

has_data=$(psql "$TARGET_DATABASE_URL" -X -A -t -v ON_ERROR_STOP=1 -c "
SELECT EXISTS (
    SELECT 1 FROM tariffs
    UNION ALL SELECT 1 FROM users
    UNION ALL SELECT 1 FROM cars
    UNION ALL SELECT 1 FROM rentals
    UNION ALL SELECT 1 FROM maintenance_logs
);
")

if [ "$has_data" = "t" ]; then
    printf '%s\n' "Target database already contains application data; skipping demo seed."
    exit 0
fi

psql "$TARGET_DATABASE_URL" -X -v ON_ERROR_STOP=1 -f /seed.sql
printf '%s\n' "Demo data seeded."
