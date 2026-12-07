# Arquitectura inicial

## Componentes

- **Frontend:** HTML, CSS y JavaScript preservados en `app/frontend/`.
- **Servidor:** aplicación Go en `app/`; sirve el frontend embebido y será el punto de entrada de la API.
- **Persistencia:** PostgreSQL, accesible únicamente desde la red privada de Docker Compose.
- **Driver:** pgx mediante la interfaz estándar `database/sql`.
- **Migraciones:** Goose, con archivos SQL en `app/migrations/` embebidos en el binario.
- **Configuración:** variables de entorno; los secretos viven fuera del control de versiones.

## Conexión y operación

El servidor requiere `DATABASE_URL` y comprueba la conexión PostgreSQL al iniciar. El endpoint `/healthz/db` verifica la conectividad en tiempo de ejecución; `/healthz` conserva la comprobación básica del proceso HTTP.

Las migraciones no se ejecutan automáticamente al arrancar el servidor. Se aplican de forma explícita mediante:

```bash
docker compose run --rm app migrate
```

El comando utiliza Goose y las migraciones SQL embebidas en el binario. Goose registra las versiones aplicadas en `goose_db_version`. Antes de migrar un entorno con datos, se debe generar y verificar un respaldo.

## Flujo previsto

El navegador consume el mismo origen para los recursos estáticos y la API bajo `/api/v1`. El servidor valida autenticación, permisos y datos antes de ejecutar operaciones mediante consultas parametrizadas.

## Estado de esta rama

El servidor inicial sirve el frontend y expone comprobaciones HTTP y de conexión a PostgreSQL. Las migraciones están versionadas y pueden ejecutarse de forma controlada. Todavía no implementa sesiones, autorización ni endpoints de negocio. No debe considerarse listo para producción.

## Decisiones pendientes

- Contrato de sesiones y estrategia CSRF.
- Matriz de permisos de los roles.
- Límites de carga, exportaciones y paginación.
- Política de logs y auditoría.
- Catálogos y reglas de validación del inventario.
