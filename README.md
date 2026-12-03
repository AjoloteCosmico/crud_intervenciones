# CRUD de intervenciones

Sistema para la gestión de colecciones e intervenciones.

## Estado del proyecto

El repositorio se encuentra en la fase inicial de organización y definición técnica. El frontend existente se conserva en `app/frontend/`; sus datos y operaciones siguen siendo de demostración y aún no representan persistencia real.

## Estructura

- `app/`: aplicación Go y frontend.
- `docs/`: documentación técnica y decisiones de modelado.
- `scripts/`: herramientas de inspección, limpieza, importación y reportes.
- `fase1.md`: alcance y criterios de aceptación de la primera fase.

## Inicio

1. Copiar `.env.example` a `.env` y establecer valores locales.
2. Ejecutar `docker compose up --build`.

La primera versión del servidor entrega el frontend y expone un endpoint de salud. La conexión con PostgreSQL, autenticación y API de negocio se implementarán en etapas posteriores.

No introducir datos reales, contraseñas ni respaldos en Git.
