# Migraciones PostgreSQL

Esta es la ubicación única de las migraciones Goose del módulo Go.

## Convención

- Archivos SQL con prefijo numérico de versión y descripción.
- Cada archivo contiene secciones `-- +goose Up` y `-- +goose Down`.
- Las migraciones se ejecutan en orden ascendente y Goose registra su aplicación en `goose_db_version`.
- No editar una migración que ya haya sido aplicada en un entorno compartido; crear una migración nueva para corregir o ampliar el esquema.

## Migraciones iniciales

1. `20261207120000_create_inventory_schema.sql`: catálogos, objetos y trayectoria.
2. `20261207121000_create_users_and_roles.sql`: usuarios y roles de asignación única.

## Reglas de operación

1. Respaldar la base antes de aplicar migraciones en un entorno con datos.
2. Probar primero en desarrollo.
3. Verificar el estado con `goose status` y las tablas con PostgreSQL.
4. No ejecutar `down` en producción sin autorización y respaldo verificado.
5. No almacenar credenciales en este directorio ni en Git.

La conexión se obtiene de la configuración de la aplicación mediante `DATABASE_URL`. La integración del ejecutable Goose y del comando operativo se implementará en la siguiente etapa técnica.
