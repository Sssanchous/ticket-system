SELECT format('CREATE DATABASE %I', db.name)
FROM (VALUES ('tickets_db'), ('history_db'), ('notification_db')) AS db(name)
WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = db.name)
\gexec
