# Operación local

## Requisitos

- Docker Engine y Docker Compose.
- Git.
- Go 1.24 o la versión fijada en el módulo para desarrollo local.

## Preparación

1. Copiar `.env.example` a `.env`.
2. Cambiar los valores locales de ejemplo.
3. Ejecutar `docker compose up --build`.
4. Abrir `http://localhost:8080`.
5. Comprobar `http://localhost:8080/healthz`.

## Comandos

- `make up`: construir e iniciar los servicios.
- `make down`: detener los servicios.
- `make logs`: seguir los logs de la aplicación.
- `make test`: ejecutar pruebas Go.
- `make fmt`: formatear código Go.

## Advertencia

La configuración inicial es para desarrollo. Antes de desplegar deben definirse secretos fuertes, TLS, política de respaldo, monitoreo, usuarios de base de datos y controles de acceso.
