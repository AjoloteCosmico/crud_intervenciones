# Fase 1 — Estructura, arquitectura y preparación del sistema

**Repositorio:** `AjoloteCosmico/crud_intervenciones`  
**Rama de trabajo:** `fase1/estructura-inicial`  
**Estado:** planificación y preparación inicial. No representa funcionalidades ya implementadas.

## 1. Objetivo

Convertir el wireframe existente en la interfaz de un sistema de gestión de colecciones e intervenciones, con backend en Go, PostgreSQL y despliegue mediante Docker Compose. Esta fase establece una estructura mantenible, documenta decisiones y prepara la integración progresiva sin alterar innecesariamente el diseño aprobado.

El HTML actual es una referencia funcional de interfaz: contiene navegación, formularios, catálogo, panel de detalle y datos/gráficas simulados. La simulación debe sustituirse por operaciones reales contra la API, conservando la presentación y los flujos visuales existentes.

## 2. Principios de trabajo

- Preservar el diseño, estilos, componentes y comportamiento visual del wireframe salvo cambios solicitados.
- Trasladar el frontend existente a `app/frontend/`, manteniendo sus recursos y referencias.
- No trabajar directamente sobre `master`; los cambios se desarrollan en ramas y se integran mediante revisión.
- No inventar ni importar datos reales hasta contar con el inventario de origen, reglas de limpieza y autorización correspondientes.
- No versionar secretos, credenciales, archivos `.env`, respaldos con datos personales ni exportaciones sensibles.
- Mantener trazabilidad de cambios y operaciones relevantes.
- Documentar decisiones pendientes antes de fijar un esquema irreversible.

## 3. Tecnologías previstas

| Componente | Tecnología |
|---|---|
| Backend | Go |
| HTTP/API | `net/http` y middleware propio |
| Base de datos | PostgreSQL |
| Driver PostgreSQL | pgx |
| Migraciones | Goose |
| Autenticación | Sesiones seguras y contraseñas con Argon2id |
| Frontend | HTML, CSS y JavaScript existentes |
| Gráficas | Chart.js cuando corresponda |
| Contenedores | Docker y Docker Compose |
| Inspección y limpieza | Python y SQL |
| Respaldos | `pg_dump`, cifrado con age |

Las versiones concretas se fijarán en los archivos de construcción y dependencias durante la implementación.

## 4. Estructura objetivo del repositorio

Se utilizará una sola ubicación para las migraciones: `app/migrations/`. El módulo Go vive en `app/`, por lo que esta ubicación permite empaquetar y ejecutar migraciones desde el mismo contexto.

```text
crud_intervenciones/
├── README.md
├── fase1.md
├── .gitignore
├── .env.example
├── docker-compose.yml
├── Makefile
├── docs/
│   ├── arquitectura.md
│   ├── modelo_datos.md
│   ├── analisis_datos_origen.md
│   ├── respaldos.md
│   └── operacion.md
├── app/
│   ├── Dockerfile
│   ├── go.mod
│   ├── go.sum
│   ├── cmd/
│   │   └── server/
│   │       └── main.go
│   ├── internal/
│   │   ├── auth/
│   │   ├── config/
│   │   ├── db/
│   │   ├── handlers/
│   │   ├── middleware/
│   │   ├── models/
│   │   └── services/
│   ├── migrations/
│   └── frontend/
│       ├── index.html
│       └── assets/
│           ├── images/
│           ├── css/
│           └── js/
└── scripts/
    ├── inspect/
    ├── clean/
    ├── import/
    └── reports/
```

La estructura se creará gradualmente. No se agregarán carpetas vacías sin propósito; los directorios nuevos llevarán código o documentación inicial que explique su responsabilidad.

## 5. Integración del frontend

1. Trasladar el HTML, imágenes, diagramas y demás recursos existentes a `app/frontend/`.
2. Conservar los nombres de archivo y corregir únicamente las rutas que resulten necesarias para que los recursos carguen desde la nueva ubicación.
3. Revisar referencias a imágenes que actualmente no coinciden con los nombres reales del repositorio. No renombrar recursos sin comprobar primero sus referencias.
4. Mantener el wireframe como referencia de diseño. No rediseñar pantallas durante la integración.
5. Separar progresivamente CSS y JavaScript solo cuando sea seguro y sin cambiar el resultado visual.
6. Sustituir los datos de ejemplo, login simulado, CRUD local y mensajes simulados por llamadas a la API.
7. Mantener estados de carga, validaciones, errores y confirmaciones en la interfaz.

El backend podrá servir los archivos estáticos desde el directorio embebido en el módulo Go mediante `embed.FS`. La ruta de origen será `frontend/` relativa al paquete que declara el embed.

## 6. Modelo de datos y trazabilidad

El modelo definitivo debe validarse contra las fuentes originales y los requerimientos operativos antes de crear migraciones de producción.

Como criterio general, las entidades que requieran auditoría contemplarán:

- `created_at`: fecha de creación.
- `created_by`: usuario que creó el registro, cuando aplique.
- `updated_at`: última modificación.
- `updated_by`: usuario que realizó la última modificación.
- `deleted_at`: baja lógica, cuando aplique.

Las bajas ordinarias serán lógicas cuando la conservación histórica sea necesaria. Las relaciones, catálogos, restricciones, índices y reglas de unicidad se definirán en `docs/modelo_datos.md` después de analizar los datos de origen.

## 7. Usuarios, autenticación y roles

Roles iniciales propuestos:

- **Consulta:** acceso de lectura a los módulos y reportes autorizados.
- **Edición:** consulta y modificación de registros permitidos.
- **Administrador:** administración de usuarios, permisos y catálogos, además de las operaciones autorizadas de mantenimiento.

Requisitos mínimos:

- Contraseñas almacenadas con Argon2id; nunca en texto plano.
- Sesiones protegidas, cookies `HttpOnly`, `Secure` en HTTPS y política `SameSite` adecuada.
- Protección CSRF en operaciones autenticadas basadas en cookies.
- Middleware de autenticación y autorización por rol.
- Registro de eventos relevantes de autenticación y cambios.
- No confiar en controles de permisos implementados únicamente en el frontend.

## 8. API

La API será REST, versionada bajo `/api/v1`. Los recursos y contratos concretos se documentarán antes de conectar cada pantalla.

Criterios:

- Respuestas JSON consistentes.
- Códigos HTTP semánticos.
- Validación de entradas en servidor.
- Paginación y filtros para listados.
- Límites razonables de tamaño y frecuencia.
- Errores sin trazas internas ni datos sensibles.
- Autorización en cada operación, no solo al entrar a una pantalla.

Los endpoints de autenticación, usuarios, catálogo de objetos, detalle, historial, catálogos auxiliares y reportes se implementarán por etapas.

## 9. Inspección, limpieza e importación de datos

Antes de importar:

1. Identificar archivos, formatos, codificación, hojas y tablas disponibles.
2. Generar un inventario de columnas, tipos, nulos, duplicados, rangos y cardinalidades.
3. Detectar inconsistencias sin sobrescribir los originales.
4. Documentar reglas de normalización, equivalencias y valores no interpretables.
5. Generar una salida de limpieza reproducible y un reporte de cambios.
6. Validar muestras con responsables del dato.
7. Ejecutar importaciones controladas y reconciliar totales.

Los archivos originales se conservarán sin modificación en un espacio de trabajo protegido y fuera del repositorio Git. Los scripts deben poder ejecutarse nuevamente sin duplicar registros ni producir cambios inesperados.

## 10. Información sensible

La aplicación contemplará la variable de entorno `SENSIBLE_INFO` para controlar la protección de campos sensibles.

Formato de configuración acordado:

```text
SENSIBLE_INFO=valor,inventario_exacto
```

La lista definitiva de campos debe validarse con el responsable de los datos. La protección debe aplicarse en backend y contemplar almacenamiento, logs, exportaciones y respuestas de API. No se debe asumir que ocultar un campo en pantalla equivale a protegerlo.

## 11. Dashboard y reportes

Los indicadores y gráficas dejarán de depender de constantes JavaScript o arreglos de demostración. Los resultados deberán calcularse desde consultas controladas en el backend.

Los reportes deben especificar:

- población y filtros aplicados;
- fecha de corte;
- criterios de inclusión y exclusión;
- totales y subtotales reconciliables;
- permisos necesarios;
- formato de exportación autorizado.

No se publicarán datos personales en reportes agregados. Los formatos de exportación y sus campos se definirán con los usuarios responsables.

## 12. Docker y configuración

Docker Compose coordinará la aplicación y PostgreSQL. La base de datos no expondrá su puerto al host de forma predeterminada; la comunicación se realizará por la red interna de Compose. Solo se publicará el puerto necesario de la aplicación.

Requisitos:

- Configuración por variables de entorno.
- Archivo `.env.example` con nombres y valores ficticios, sin secretos.
- `.env` excluido de Git.
- Imagen de aplicación multi-stage.
- Proceso en contenedor con usuario no privilegiado.
- Volumen persistente para PostgreSQL.
- Healthcheck de base de datos y dependencias de arranque.
- Migraciones ejecutadas de forma controlada.
- Logs dirigidos a stdout/stderr.

## 13. Respaldos y recuperación

Los respaldos de PostgreSQL se realizarán con `pg_dump` y se cifrarán con age antes de salir del entorno protegido.

La documentación de operación definirá:

- periodicidad y retención;
- destino y responsables;
- gestión y custodia de claves;
- verificación de integridad;
- procedimiento de restauración;
- pruebas periódicas de recuperación.

Un respaldo no se considerará válido hasta comprobar que puede restaurarse.

## 14. Seguridad y operación

- Validar y normalizar entradas en servidor.
- Usar consultas parametrizadas.
- Aplicar mínimo privilegio a usuarios y servicios.
- No registrar contraseñas, tokens ni valores sensibles.
- Configurar HTTPS en el entorno publicado.
- Establecer encabezados de seguridad y política de CORS restrictiva si se requiere.
- Limitar tamaño de solicitudes y validar tipos de archivo cuando existan cargas.
- Mantener dependencias actualizadas y revisar vulnerabilidades.
- Documentar instalación, actualización, migración, respaldo y restauración.

## 15. Etapas de implementación

### Etapa 1 — Estructura y documentación
- Crear rama de trabajo.
- Organizar el frontend bajo `app/frontend/`.
- Crear documentación de arquitectura, datos y operación.
- Añadir configuración de ejemplo y archivos base de Docker.
- Mantener intacta la rama principal.

### Etapa 2 — Base técnica
- Inicializar módulo Go.
- Configurar PostgreSQL y conexión pgx.
- Integrar Goose.
- Añadir servidor HTTP, configuración y healthcheck.
- Servir el frontend existente.

### Etapa 3 — Seguridad y usuarios
- Implementar autenticación, sesiones y roles.
- Añadir middleware y auditoría.
- Probar accesos permitidos y denegados.

### Etapa 4 — Datos y API
- Documentar modelo validado.
- Implementar migraciones.
- Crear endpoints y pruebas.
- Ejecutar inspección, limpieza e importación controlada.

### Etapa 5 — Integración de interfaz
- Conectar login, listados, detalle, formularios y filtros.
- Implementar paginación y manejo de errores.
- Sustituir gráficas y reportes simulados por datos reales.

### Etapa 6 — Operación y entrega
- Configurar respaldos cifrados.
- Probar restauración.
- Ejecutar pruebas de seguridad y aceptación.
- Documentar despliegue y mantenimiento.

## 16. Criterios de aceptación de la Fase 1

- [ ] Existe una rama de trabajo independiente de `master`.
- [ ] El frontend y sus recursos están organizados en `app/frontend/`.
- [ ] Las rutas de los recursos se resuelven correctamente sin cambios visuales no aprobados.
- [ ] Existe documentación de arquitectura y decisiones pendientes.
- [ ] Existe configuración de ejemplo sin secretos.
- [ ] Docker Compose no publica PostgreSQL al host por defecto.
- [ ] La estructura Go y la estrategia de migraciones están definidas.
- [ ] Se identificaron los comportamientos simulados que deberán conectarse a la API.
- [ ] No se incorporaron datos reales ni credenciales al repositorio.

## 17. Decisiones pendientes de validación

- Esquema definitivo y relaciones de la base de datos.
- Catálogos y reglas de normalización.
- Campos que integrarán `SENSIBLE_INFO`.
- Política de conservación y baja lógica por entidad.
- Alcance de los reportes y permisos de exportación.
- Política de respaldo, retención y custodia de claves.
- Datos de origen y reglas de reconciliación.

Este documento describe el plan de trabajo. Cada criterio se marcará como completado únicamente después de implementar y verificar el cambio correspondiente.
