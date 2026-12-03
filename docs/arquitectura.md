# Arquitectura inicial

## Componentes

- **Frontend:** HTML, CSS y JavaScript preservados en `app/frontend/`.
- **Servidor:** aplicación Go en `app/`; sirve el frontend embebido y será el punto de entrada de la API.
- **Persistencia:** PostgreSQL, accesible únicamente desde la red privada de Docker Compose.
- **Migraciones:** Goose, con archivos en `app/migrations/`.
- **Configuración:** variables de entorno; los secretos viven fuera del control de versiones.

## Flujo previsto

El navegador consume el mismo origen para los recursos estáticos y la API bajo `/api/v1`. El servidor valida autenticación, permisos y datos antes de ejecutar operaciones mediante consultas parametrizadas.

## Estado de esta rama

El servidor inicial sirve el frontend y `/healthz`. Todavía no implementa conexión a PostgreSQL, sesiones, autorización ni endpoints de negocio. No debe considerarse listo para producción.

## Decisiones pendientes

- Contrato de sesiones y estrategia CSRF.
- Límites de carga, exportaciones y paginación.
- Política de logs y auditoría.
- Esquema de datos aprobado.
