# Pruebas de imágenes en VPS

Ejecutar después de que el código de imágenes esté implementado y fusionado en first-mvp-demo.

## Despliegue

Desde /var/www/crud_intervenciones:

    git status --short
    git switch first-mvp-demo
    git pull --ff-only origin first-mvp-demo
    docker compose config
    docker compose build app
    docker compose run --rm app migrate
    docker compose up -d --no-deps --force-recreate app
    docker compose ps
    docker compose logs --tail=100 app
    curl -fsS https://intervenciones.u-topia.space/healthz

En .env, configurar IMAGE_UPLOAD_DIR=/data/uploads, IMAGE_MAX_WIDTH=1920, IMAGE_MAX_HEIGHT=1920, IMAGE_MAX_BYTES=15728640 e IMAGE_MAX_UPLOAD_BYTES=52428800. No versionar .env.

## Preparar muestras

    mkdir -p /tmp/image-tests
    python3 - <<'PY'
    from PIL import Image
    p='/tmp/image-tests'
    Image.new('RGB',(800,600),(180,80,60)).save(p+'/valid.jpg',quality=90)
    Image.new('RGBA',(800,600),(20,80,180,120)).save(p+'/alpha.png')
    Image.new('RGB',(3000,2400),(80,120,180)).save(p+'/large.jpg',quality=95)
    Image.new('RGB',(800,600),(20,120,80)).save(p+'/fake.txt',format='PNG')
    PY

## Autenticación para curl

Inicia sesión en el navegador con rol edicion. En DevTools > Application > Cookies, copia localmente los valores de intervenciones_session e intervenciones_csrf. No compartas esos valores ni los pegues en conversaciones.

    export BASE='https://intervenciones.u-topia.space'
    export OBJECT_ID='ID_DE_UN_OBJETO_EXISTENTE'
    read -rsp 'Cookie de sesión: ' SESSION; echo
    read -rsp 'Token CSRF: ' CSRF; echo

## Casos esperados

1. JPEG dentro de límites: HTTP 201 y processed=false.
2. Imagen que excede ancho/alto o peso: primer envío HTTP 409, requires_confirmation=true y sin archivo persistido.
3. Reenvío explícito con confirmar_reduccion=true: HTTP 201 y processed=true; solo queda la salida.
4. PNG transparente: conserva canal alfa.
5. Extensión/MIME falsos o archivo corrupto: HTTP 400/415.
6. Sin sesión: 401. Rol consulta al cargar: 403.
7. Endpoint de auditoría con rol consulta/edicion: 403; con administrador: 200.
8. GET de imagen sin sesión: 401.

Ejemplo de envío válido:

    curl -i -b "intervenciones_session=$SESSION" -H "X-CSRF-Token: $CSRF" -F 'imagen=@/tmp/image-tests/valid.jpg;type=image/jpeg' "$BASE/api/v1/objetos/$OBJECT_ID/imagen"

Primera validación de imagen grande:

    curl -i -b "intervenciones_session=$SESSION" -H "X-CSRF-Token: $CSRF" -F 'imagen=@/tmp/image-tests/large.jpg;type=image/jpeg' "$BASE/api/v1/objetos/$OBJECT_ID/imagen"

Confirmar reducción (reenviar el archivo):

    curl -i -b "intervenciones_session=$SESSION" -H "X-CSRF-Token: $CSRF" -F 'imagen=@/tmp/image-tests/large.jpg;type=image/jpeg' -F 'confirmar_reduccion=true' "$BASE/api/v1/objetos/$OBJECT_ID/imagen"

Descargar la imagen vigente:

    curl -fS -b "intervenciones_session=$SESSION" "$BASE/api/v1/objetos/$OBJECT_ID/imagen" -o /tmp/image-tests/result
    file /tmp/image-tests/result

Al terminar:

    unset SESSION CSRF
    rm -rf /tmp/image-tests

No ejecutar todavía estos casos contra producción hasta que los endpoints y la interfaz existan. La validación definitiva debe comprobar que no quedó archivo original excedido y que la auditoría identifica al usuario que cargó y autorizó el procesamiento.
