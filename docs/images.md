# Gestión de imágenes de objetos

## Política

- Almacenamiento persistente fuera del repositorio y del webroot: /data/uploads.
- Límites de ancho y alto en píxeles, y peso final, configurables por variables IMAGE_MAX_WIDTH, IMAGE_MAX_HEIGHT e IMAGE_MAX_BYTES.
- Límite de transporte independiente IMAGE_MAX_UPLOAD_BYTES para permitir subir una imagen grande y pedir autorización para reducirla.
- Formatos admitidos: JPEG, PNG y WebP. El backend valida el contenido decodificado y no confía en extensión ni Content-Type declarados.
- Dentro de los límites: guardar el archivo validado sin alterarlo.
- Fuera de los límites: pedir confirmación; no persistir el archivo durante la validación inicial.
- Con autorización: redimensionar proporcionalmente, nunca ampliar y preservar transparencia. No conservar el original excedido.
- Nombres generados por el servidor; almacenamiento fuera del webroot; acceso a imágenes mediante sesión.
- Auditoría con usuario, fecha, objeto, dimensiones y bytes de entrada/salida, operación y resultado. Consulta solo para administradores.
- Carga para roles edicion y administrador, con sesión y CSRF.

## Variables

| Variable | Predeterminado | Uso |
|---|---:|---|
| IMAGE_UPLOAD_DIR | /data/uploads | Directorio persistente |
| IMAGE_MAX_WIDTH | 1920 | Ancho máximo |
| IMAGE_MAX_HEIGHT | 1920 | Alto máximo |
| IMAGE_MAX_BYTES | 15728640 | Peso final, 15 MiB |
| IMAGE_MAX_UPLOAD_BYTES | 52428800 | Límite de transporte, 50 MiB |

## API prevista

POST /api/v1/objetos/{id}/imagen con multipart field imagen. Si rebasa límites, HTTP 409 y requires_confirmation=true. Para autorizar reducción, reenviar el mismo archivo con confirmar_reduccion=true.
GET /api/v1/objetos/{id}/imagen sirve la imagen con sesión.
GET /api/v1/admin/imagenes/auditoria?objeto_id={id}&limit=50 requiere administrador.

## Estado

Este documento describe el contrato funcional; no considerar la función operativa hasta que el handler, interfaz y pruebas automatizadas estén implementados y validados.
