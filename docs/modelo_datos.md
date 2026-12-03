# Modelo de datos — borrador

El modelo relacional definitivo se definirá después de inspeccionar y validar las fuentes de datos y los procesos del área responsable.

## Entidades por analizar

- Objeto o pieza.
- Tipo y catálogos asociados.
- Autoría y atribuciones.
- Adquisición.
- Ubicación y movimientos de resguardo.
- Intervenciones y su historial.
- Usuarios, roles y permisos.
- Registro de auditoría.

## Reglas

- Definir claves primarias y foráneas explícitas.
- Documentar nulabilidad, dominios y cardinalidades.
- Evitar almacenar listas serializadas cuando representen relaciones consultables.
- Añadir índices a claves de relación y campos de búsqueda justificados.
- Definir baja lógica y retención por entidad.
- Incorporar campos de auditoría donde el proceso lo requiera.

## Pendiente

No crear migraciones de negocio hasta validar nombres, tipos, reglas de unicidad y equivalencias con el inventario de origen.
