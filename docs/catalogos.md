# Catálogos, formularios y reglas de captura

> **Alcance:** documentación del comportamiento implementado en la rama `feature/crud-objetos`, contrastando las migraciones PostgreSQL con los formularios del frontend y las validaciones de la API. Describe el código actual; no propone reglas de negocio nuevas.

## 1. Resumen del modelo

Los catálogos que alimentan el formulario de objetos son:

- **Tipos** (`tipo`): clasificación del objeto.
- **Ubicaciones** (`ubicacion`): estructura física de resguardo.
- **Adquisiciones** (`adquisicion`): forma o procedencia de adquisición registrada.

La entidad central es `objeto`. Cada objeto puede referenciar opcionalmente un registro de cada uno de esos tres catálogos. Los movimientos se registran en `trayectoria` y relacionan un objeto con una ubicación de origen y otra de destino.

### Relaciones

| Relación | Cardinalidad | Implementación |
|---|---:|---|
| `tipo` → `objeto` | 1 a N | `objeto.id_tipo → tipo.id_tipo` |
| `ubicacion` → `objeto` | 1 a N | `objeto.id_ubicacion → ubicacion.id_ubicacion` |
| `adquisicion` → `objeto` | 1 a N | `objeto.id_adquisicion → adquisicion.id_adquisicion` |
| `objeto` → `trayectoria` | 1 a N | `trayectoria.id_objeto → objeto.id_objeto` |
| `ubicacion` → `trayectoria` (origen) | 1 a N | `trayectoria.ubicacion_origen_id → ubicacion.id_ubicacion` |
| `ubicacion` → `trayectoria` (destino) | 1 a N | `trayectoria.ubicacion_destino_id → ubicacion.id_ubicacion` |

Las relaciones de catálogos hacia objetos son opcionales en el esquema: sus claves foráneas aceptan `NULL`. La relación de trayectoria hacia objeto también conserva la nulabilidad de la columna original `id_objeto`, aunque el endpoint de movimientos trabaja con un objeto existente. Las nuevas referencias de ubicación de trayectoria aceptan `NULL`.

Las claves foráneas usan el comportamiento restrictivo predeterminado de PostgreSQL: no se puede eliminar un registro de catálogo que esté referenciado. La API traduce esos casos en respuestas `409 Conflict`.

## 2. Catálogo de tipos

**Tabla:** `tipo`

| Campo | Tipo SQL | Nulable | Uso |
|---|---|---:|---|
| `id_tipo` | `INTEGER IDENTITY` | No | Clave primaria autogenerada. |
| `nombre` | `VARCHAR(100)` | No | Nombre visible del tipo. |

**Formulario:** “Nuevo tipo” / “Editar tipo”.

| Campo del formulario | Control | Reglas |
|---|---|---|
| Nombre del tipo (`nombre`) | Texto | Obligatorio; máximo 100 caracteres. Se recortan espacios al inicio y al final. |

**Validación en API:**
- Rechaza nombre vacío.
- Rechaza más de 100 caracteres.
- Impide duplicados comparando `LOWER(BTRIM(nombre))`: la comparación no distingue mayúsculas/minúsculas y elimina espacios exteriores.
- La regla de duplicidad se verifica en la aplicación; la migración no crea una restricción o índice único para `tipo.nombre`.

**Operaciones:** consulta, alta, edición y eliminación. La eliminación falla si el tipo está asignado a uno o más objetos.

## 3. Catálogo de ubicaciones

**Tabla:** `ubicacion`

| Campo | Tipo SQL | Nulable | Regla del formulario |
|---|---|---:|---|
| `id_ubicacion` | `INTEGER IDENTITY` | No | Clave primaria autogenerada. |
| `almacen` | `VARCHAR(100)` | Sí | Máximo 100 caracteres. |
| `sala` | `VARCHAR(100)` | Sí | Máximo 100 caracteres. |
| `rack` | `VARCHAR(50)` | Sí | Máximo 50 caracteres. |
| `contenedor` | `VARCHAR(50)` | Sí | Máximo 50 caracteres. |
| `charola` | `VARCHAR(50)` | Sí | Máximo 50 caracteres. |
| `caja` | `VARCHAR(50)` | Sí | Máximo 50 caracteres. |

**Formulario:** “Nueva ubicación” / “Editar ubicación”. Todos los campos son opcionales individualmente. Se exige que al menos uno contenga un valor.

**Validación en API:**
- Se recortan espacios al inicio y al final.
- Al menos uno de los seis campos debe quedar no vacío.
- Se validan las longitudes indicadas en la tabla.
- Los valores vacíos se almacenan como `NULL`.
- No hay regla de unicidad: pueden existir ubicaciones con la misma combinación de datos.

**Representación:** la etiqueta de ubicación se construye concatenando los componentes no vacíos con ` · `. Para rack, contenedor, charola y caja se antepone su nombre de componente (por ejemplo, “Rack 2”). El nombre calculado no es una columna persistida.

**Uso en el formulario de objetos:** se consulta `GET /api/v1/catalogos/ubicaciones`; la opción “Sin asignar” permite dejar `objeto.id_ubicacion` en `NULL`.

**Uso en movimientos:** las ubicaciones se cargan como opciones de destino. El movimiento registra el ID de ubicación, no una copia libre de su descripción.

**Operaciones:** consulta, alta, edición y eliminación. La eliminación falla si la ubicación está referenciada por objetos o movimientos.

## 4. Catálogo de adquisiciones

**Tabla:** `adquisicion`

| Campo | Tipo SQL | Nulable | Uso |
|---|---|---:|---|
| `id_adquisicion` | `INTEGER IDENTITY` | No | Clave primaria autogenerada. |
| `nombre` | `VARCHAR(100)` | No | Nombre de la adquisición. |

**Formulario:** “Nueva adquisición” / “Editar adquisición”.

| Campo del formulario | Control | Reglas |
|---|---|---|
| Nombre de la adquisición (`nombre`) | Texto | Obligatorio; máximo 100 caracteres. |

**Validación en API:**
- Se recortan espacios al inicio y al final.
- Rechaza nombre vacío o mayor de 100 caracteres.
- Impide duplicados comparando `LOWER(BTRIM(nombre))`, excluyendo el registro actual al editar.
- La regla de duplicidad se verifica en la aplicación; la migración no crea una restricción o índice único para `adquisicion.nombre`.

**Uso en el formulario de objetos:** `objeto.id_adquisicion` es opcional; puede permanecer en `NULL`.

**Operaciones:** consulta, alta, edición y eliminación. La eliminación falla si está asignada a uno o más objetos.

## 5. Formulario de objetos y referencias a catálogos

**Tabla:** `objeto`. El formulario se genera en `app/frontend/object-editor.js`.

### Identificación y relaciones

| Campo | Tipo SQL | Nulable | Control / comportamiento |
|---|---|---:|---|
| `id_objeto` | `INTEGER IDENTITY` | No | Clave primaria; no editable en el formulario. |
| `nombre` | `VARCHAR(150)` | Sí en esquema | Texto, obligatorio en la API y formulario; máximo 150 caracteres. |
| `id_tipo` | `INTEGER` FK a `tipo` | Sí | Selector de tipos; opcional. |
| `id_adquisicion` | `INTEGER` FK a `adquisicion` | Sí | Selector de adquisiciones; opcional. |
| `id_ubicacion` | `INTEGER` FK a `ubicacion` | Sí | Selector de ubicación actual; opcional al crear. En edición queda bloqueado. |

La ubicación actual no debe cambiarse editando directamente el objeto: el formulario deshabilita ese selector al editar y la API rechaza un cambio de `id_ubicacion` con `409 movement_required`. Para cambiarla se registra un movimiento, que actualiza el objeto y crea el registro histórico dentro de una transacción.

### Campos descriptivos

| Campo | Tipo SQL | Nulable | Control / detalle |
|---|---|---:|---|
| `tema` | `VARCHAR(150)` | Sí | Texto. |
| `primer_autor` | `VARCHAR(150)` | Sí | Texto. |
| `segundo_autor` | `VARCHAR(150)` | Sí | Texto. |
| `tercer_autor` | `VARCHAR(150)` | Sí | Texto. |
| `prima_principal` | `VARCHAR(150)` | Sí | Texto; significado funcional pendiente de confirmación. |
| `prima_secundaria` | `VARCHAR(150)` | Sí | Texto; significado funcional pendiente de confirmación. |
| `prima_terciaria` | `VARCHAR(150)` | Sí | Texto; significado funcional pendiente de confirmación. |
| `tecnica_principal` | `VARCHAR(150)` | Sí | Texto. |
| `tecnica_secundaria` | `VARCHAR(150)` | Sí | Texto. |
| `tecnica_terciaria` | `VARCHAR(150)` | Sí | Texto. |
| `inscripcion` | `TEXT` | Sí | Área de texto. |
| `epoca` | `VARCHAR(100)` | Sí | Texto. |
| `origen` | `VARCHAR(150)` | Sí | Texto. |
| `descripcion` | `TEXT` | Sí | Área de texto. |
| `anotacion` | `TEXT` | Sí | Área de texto. |

### Dimensiones

| Campo | Tipo SQL | Nulable | Control / validación |
|---|---|---:|---|
| `largo_alto` | `NUMERIC(10,2)` | Sí | Numérico; mínimo 0, máximo 99,999,999.99, paso 0.01. |
| `ancho` | `NUMERIC(10,2)` | Sí | Numérico; mismas reglas. |
| `espesor` | `NUMERIC(10,2)` | Sí | Numérico; mismas reglas. |
| `diametro` | `NUMERIC(10,2)` | Sí | Numérico; mismas reglas. |

Las cuatro dimensiones son opcionales. La API valida que, si se envían, sean finitas y estén dentro del rango permitido.

### Imagen e inventario anterior

| Campo | Tipo SQL | Nulable | Control / detalle |
|---|---|---:|---|
| `calidad_imagen` | `VARCHAR(50)` | Sí | Selector: sin especificar, Alta, Media o Baja. |
| `ubicacion_imagen` | `TEXT` | Sí | Texto. |
| `inventario_anterior` | `VARCHAR(100)` | Sí | Texto. |
| `folio_real_imagen` | `VARCHAR(150)` | Sí | Texto. |

### Validaciones y comportamiento del guardado

- El formulario marca `nombre` como obligatorio y limita su longitud a 150 caracteres.
- El backend exige nombre no vacío y máximo 150 caracteres.
- Las dimensiones aceptan valores nulos; cuando se proporcionan deben estar entre 0 y 99,999,999.99.
- Los IDs de catálogo, si se proporcionan, deben ser enteros positivos. La integridad referencial se completa con las claves foráneas de PostgreSQL.
- Los campos de texto opcionales se envían como `null` cuando están vacíos.
- El `PUT` reemplaza el conjunto de campos editables enviado; los campos opcionales omitidos o enviados como `null` quedan sin valor. El frontend envía el formulario completo.
- La baja de un objeto es lógica: se actualizan `deleted_at` y `deleted_by`; el objeto deja de aparecer en el catálogo activo, pero se conserva su historial.

**Nota de implementación sobre longitudes:** varios controles de texto del formulario aplican `maxlength=150` de manera genérica, mientras que la base tiene límites más cortos en `epoca`, `inventario_anterior` y `calidad_imagen`. El backend valida explícitamente el nombre y las dimensiones, pero no contiene validación individual de longitud para todos los campos descriptivos. En esos casos la restricción final corresponde al tipo SQL y puede producir un error al guardar.

## 6. Trayectorias y movimientos

**Tabla:** `trayectoria`. La migración original se conserva y se amplía con metadatos de movimiento.

### Campos originales conservados

| Campo | Tipo SQL | Nulable | Descripción |
|---|---|---:|---|
| `id_trayectoria` | `INTEGER IDENTITY` | No | Clave primaria. |
| `fecha_inicio` | `DATE` | Sí | Fecha histórica original. |
| `fecha_termino` | `DATE` | Sí | Fecha histórica original. |
| `destino` | `VARCHAR(150)` | Sí | Destino histórico original / compatibilidad. |
| `id_objeto` | `INTEGER` FK a `objeto` | Sí en esquema | Objeto relacionado. |

### Campos añadidos

| Campo | Tipo SQL | Nulable | Descripción |
|---|---|---:|---|
| `fecha_movimiento` | `DATE` | No tras completar migración | Fecha del movimiento. |
| `ubicacion_origen_id` | `INTEGER` FK a `ubicacion` | Sí | Ubicación anterior del objeto. |
| `ubicacion_destino_id` | `INTEGER` FK a `ubicacion` | Sí | Ubicación destino. |
| `responsable` | `VARCHAR(180)` | Sí | Responsable del movimiento. |
| `motivo` | `VARCHAR(500)` | Sí | Motivo. |
| `observaciones` | `TEXT` | Sí | Observaciones adicionales. |
| `created_at` | `TIMESTAMPTZ` | No | Fecha de registro; default `NOW()`. |
| `updated_at` | `TIMESTAMPTZ` | No | Última actualización; default `NOW()`. |
| `created_by` | `INTEGER` FK a `usuario` | Sí | Usuario que registró. |
| `updated_by` | `INTEGER` FK a `usuario` | Sí | Usuario que actualizó. |

La migración de compatibilidad completa `fecha_movimiento` con `fecha_termino` o `fecha_inicio` cuando está vacía, y completa las marcas de tiempo sin sustituir los datos históricos.

### Formulario de movimiento

| Campo | Control | Reglas |
|---|---|---|
| `fecha_movimiento` | Fecha | Obligatoria; formato API `YYYY-MM-DD`. |
| `ubicacion_destino_id` | Selector de ubicación | Obligatorio; debe existir. |
| `responsable` | Texto | Obligatorio; máximo 180 caracteres. |
| `motivo` | Texto | Obligatorio; máximo 500 caracteres. |
| `observaciones` | Área de texto | Opcional; máximo 10,000 caracteres. |

**Reglas del backend:**
- Exige destino, responsable y motivo.
- Comprueba que la fecha sea una fecha real en formato `YYYY-MM-DD`.
- Rechaza una ubicación destino inexistente.
- Rechaza un movimiento hacia la misma ubicación actual (`409 same_location`).
- Obtiene la ubicación origen desde `objeto.id_ubicacion`; no la recibe del cliente.
- En una transacción, inserta la trayectoria y actualiza `objeto.id_ubicacion`. Si alguna operación falla, no confirma parcialmente el movimiento.
- La etiqueta de destino también se copia a `trayectoria.destino` para conservar compatibilidad con el campo histórico original.

El historial se consulta por objeto y se ordena por fecha descendente. Las fechas mostradas usan `fecha_movimiento`, con respaldo en `fecha_inicio` para registros históricos.

## 7. API de catálogos

| Recurso | Método | Función |
|---|---|---|
| `/api/v1/catalogos/tipos` | GET | Listar tipos. |
| `/api/v1/catalogos/tipos` | POST | Crear tipo. |
| `/api/v1/catalogos/tipos/{id}` | PUT | Actualizar tipo. |
| `/api/v1/catalogos/tipos/{id}` | DELETE | Eliminar tipo si no está referenciado. |
| `/api/v1/catalogos/ubicaciones` | GET | Listar ubicaciones; acepta filtro opcional `q`. |
| `/api/v1/catalogos/ubicaciones` | POST | Crear ubicación. |
| `/api/v1/catalogos/ubicaciones/{id}` | PUT | Actualizar ubicación. |
| `/api/v1/catalogos/ubicaciones/{id}` | DELETE | Eliminar ubicación si no está referenciada. |
| `/api/v1/catalogos/adquisiciones` | GET | Listar adquisiciones; acepta filtro opcional `q`. |
| `/api/v1/catalogos/adquisiciones` | POST | Crear adquisición. |
| `/api/v1/catalogos/adquisiciones/{id}` | PUT | Actualizar adquisición. |
| `/api/v1/catalogos/adquisiciones/{id}` | DELETE | Eliminar adquisición si no está referenciada. |

Las operaciones de escritura requieren rol `edicion` o `administrador`; las consultas se encuentran detrás de sesión autenticada. Las escrituras también pasan por la protección CSRF de la sesión.

## 8. Migraciones que definen el estado actual

1. `20261207120000_create_inventory_schema.sql`: tablas `tipo`, `ubicacion`, `adquisicion`, `objeto` y `trayectoria`, con sus claves foráneas e índices iniciales.
2. `20261214140000_add_trayectoria_movements.sql`: añade referencias de ubicación y metadatos de movimiento a `trayectoria`.
3. `20261215120000_add_object_audit_and_logical_deletion.sql`: añade auditoría y baja lógica a `objeto`.
4. `20261216121000_add_movement_details.sql`: completa de forma compatible las columnas de movimiento, rellena fechas y marcas de tiempo faltantes y establece `created_at` / `updated_at` como obligatorias.

La migración de usuarios y roles (`20261207121000_create_users_and_roles.sql`) aporta la tabla `usuario`, referenciada por los campos de auditoría `created_by`, `updated_by` y `deleted_by`.

## 9. Consideraciones y pendientes explícitos

- El significado de `prima_principal`, `prima_secundaria` y `prima_terciaria` sigue sin confirmarse; se documentan sin reinterpretarlos.
- Los nombres de tipo y adquisición se validan para evitar duplicados desde la API, pero esa unicidad no está garantizada por un índice único en PostgreSQL. Si se requieren garantías ante escrituras concurrentes, deberá definirse una restricción o índice y una migración específica.
- La ubicación no tiene regla de unicidad compuesta.
- Los campos opcionales del esquema se mantienen opcionales para conservar compatibilidad con los datos de origen.
- Los límites HTML del formulario no sustituyen las validaciones del servidor. En particular, conviene alinear las longitudes máximas del editor de objetos con los límites de cada columna SQL.
- Este documento describe el código y las migraciones versionadas; no certifica que los datos actuales de producción estén completos o que todos los registros históricos hayan sido depurados.
