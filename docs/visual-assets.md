# Integración local de recursos vectoriales e identidad visual

Este trabajo corresponde al agente local de frontend. No debe mezclarse con la implementación del backend de imágenes.

## Estructura

- app/frontend/assets/vectors/: fuentes originales SVG, PDF, AI y EPS. Conservar sin sobrescribir.
- app/frontend/assets/images/: derivados rasterizados PNG, JPEG o WebP listos para navegador.
- app/frontend/assets/fonts/: tipografías web con licencia de uso.
- docs/visual-assets.md: inventario y decisiones de integración.

## Procedimiento

1. Inventariar formato, dimensiones, viewBox, transparencia, perfil de color, fuentes incrustadas, enlaces externos y licencia/origen.
2. Mantener intactos los originales en vectors/ y trabajar sobre copias.
3. Sanitizar SVG: retirar scripts, atributos on* (event handlers), referencias remotas, foreignObject y contenido embebido no requerido. No inyectar SVG no confiable como HTML.
4. Optimizar SVG saneado y verificar que sea autocontenido. Preferir referencias locales.
5. Rasterizar únicamente cuando el uso lo requiera; elegir dimensiones adecuadas para pantallas HiDPI.
6. Guardar derivados en assets/images/ con nombres descriptivos, minúsculas, sin espacios ni acentos. No sustituir assets actuales sin comparación.
7. Documentar fuente, derivado, uso, licencia, dimensiones/viewBox, cambios y responsable.
8. Verificar modo claro/oscuro, móvil/escritorio, contraste, recortes y carga sin recursos externos.
9. Limitar los cambios a identidad visual. Mantener la experiencia y distribución del wireframe original; no mover botones.
10. Entregar capturas antes/después, lista de assets y pruebas ejecutadas.

No cambiar endpoints, autenticación, carga de fotografías de objetos ni almacenamiento. Trabajar sobre first-mvp-demo, sin crear ramas paralelas.
