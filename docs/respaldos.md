# Respaldos y recuperación

La estrategia de respaldo debe aprobarse antes de operar con datos reales.

## Propuesta técnica

- Generar respaldos lógicos con `pg_dump`.
- Cifrar los archivos con age antes de transferirlos a su destino.
- Mantener claves fuera del servidor de base de datos y del repositorio.
- Aplicar retención y control de acceso.
- Verificar integridad y ejecutar restauraciones de prueba periódicas.

## Registro de cada respaldo

Documentar fecha, origen, versión de PostgreSQL, tamaño, resultado de cifrado, ubicación protegida y resultado de la última prueba de restauración.

Un archivo generado no se considera respaldo válido hasta que se haya comprobado su restauración.
