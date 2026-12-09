# Arquitectura — autenticación primero

## Componentes

- **Frontend:** HTML/CSS/JavaScript en `app/frontend/`. La entrada actual contiene únicamente el acceso y el shell protegido.
- **Referencia visual:** `app/frontend/index_old_usar_como_base.html` conserva el wireframe anterior para reutilizar componentes de presentación, no como aplicación ejecutable.
- **Servidor:** Go con `net/http`; PostgreSQL mediante pgx/`database/sql`.
- **Sesiones:** persistidas en PostgreSQL; el navegador recibe un token aleatorio en cookie HttpOnly. Solo se almacena su SHA-256 en la base.
- **Contraseñas:** Argon2id con salt aleatorio por contraseña.
- **Migraciones:** Goose, SQL embebido en el binario.
- **Despliegue:** Docker Compose; PostgreSQL solo en la red interna. Apache termina HTTPS y hace proxy al puerto local de la aplicación.

## Límite público y privado

Público:
- `GET /healthz`, sin información de infraestructura.
- `POST /api/v1/auth/login`.
- `GET /api/v1/auth/me` (requiere sesión).
- `POST /api/v1/auth/logout` (requiere sesión y CSRF).

Todas las demás rutas bajo `/api/v1/` pasan por middleware de sesión. Si no hay sesión válida, responden `401`; una ruta protegida todavía no implementada responde `404` después de validar la sesión. No se deben registrar rutas de negocio directamente en el mux público.

## Controles de autenticación

- Argon2id, salt aleatorio y comparación en tiempo constante.
- Respuesta genérica ante credenciales incorrectas.
- Sesiones aleatorias de 256 bits; en PostgreSQL solo se guarda el hash del token.
- Caducidad absoluta de ocho horas y revocación en cierre de sesión.
- Cookie de sesión `HttpOnly`, `SameSite=Lax`, `Secure` en producción HTTPS.
- Cookie CSRF legible por JavaScript, ligada mediante hash a la sesión; las operaciones no seguras requieren cabecera `X-CSRF-Token` y mismo origen.
- Límite persistente de intentos por IP y hash de correo en ventana de 15 minutos.
- Usuarios y roles inactivos no pueden iniciar sesión.
- No existe registro público, recuperación abierta ni contraseña predeterminada.
- El administrador inicial se crea desde un comando interactivo del contenedor.

## Migraciones y comandos

Las migraciones no se ejecutan al iniciar el servidor:

```bash
docker compose run --rm app migrate
docker compose run --rm app create-admin
```

El segundo comando solicita nombre, correo y contraseña en una terminal; la contraseña no se imprime ni se pasa como variable de entorno.

## Estado y límites conocidos

La rama implementa el cimiento de autenticación, sesiones, CSRF, protección de rutas y pantalla de acceso. Aún no es una certificación de seguridad ni está lista para abrirse a usuarios: debe pasar compilación, pruebas, revisión de configuración del proxy/TLS y pruebas de sesión en el VPS.

Todavía no hay matriz de permisos por rol, MFA, recuperación de contraseña, administración web de usuarios, auditoría de eventos completa ni endpoints de negocio. No deben crearse ni exponerse módulos de inventario hasta que estas etapas se definan e implementen.

## Reglas para futuras rutas

1. Toda ruta de negocio se monta exclusivamente detrás de `RequireSession`.
2. Toda operación que modifique estado exige validación de origen y CSRF.
3. La autorización se comprueba en servidor para cada operación; la interfaz nunca es la frontera de seguridad.
4. Consultas parametrizadas, validación de entradas y respuestas sin datos internos.
5. Ninguna información sensible en logs, URL, errores ni almacenamiento del navegador.
