import { catalogRequest as api, notify } from './catalog-components.js';

const $ = (selector, root = document) => root.querySelector(selector);

const TEXT_FIELDS = [
  ["tema","Tema","text"], ["primer_autor","Primer autor","text"],
  ["segundo_autor","Segundo autor","text"], ["tercer_autor","Tercer autor","text"],
  ["prima_principal","Prima principal","text"], ["prima_secundaria","Prima secundaria","text"],
  ["prima_terciaria","Prima terciaria","text"], ["tecnica_principal","Técnica principal","text"],
  ["tecnica_secundaria","Técnica secundaria","text"], ["tecnica_terciaria","Técnica terciaria","text"],
  ["inscripcion","Inscripción","textarea"], ["epoca","Época","text"], ["origen","Origen","text"],
  ["largo_alto","Largo / alto (cm)","number"], ["ancho","Ancho (cm)","number"],
  ["espesor","Espesor (cm)","number"], ["diametro","Diámetro (cm)","number"],
  ["descripcion","Descripción","textarea"], ["anotacion","Anotación","textarea"],
  ["calidad_imagen","Calidad de imagen","quality"], ["ubicacion_imagen","Ubicación de la imagen","text"],
  ["inventario_anterior","Inventario anterior","text"], ["folio_real_imagen","Folio real de imagen","text"]
];

let dialog;
let activeRole = "consulta";
let busy = false;


function escapeHTML(value) {
  return String(value ?? "").replace(/[&<>"']/g, c => ({
    "&":"&amp;", "<":"&lt;", ">":"&gt;", '"':"&quot;", "'":"&#39;"
  })[c]);
}


async function catalogOptions(path) {
  const payload = await api(path);
  return Array.isArray(payload?.data) ? payload.data : [];
}
function fieldMarkup([name, label, type]) {
  const id = "obj-" + name;
  let control;
  if (type === "textarea") control = `<textarea class="input" id="${id}" name="${name}" rows="3"></textarea>`;
  else if (type === "quality") control = `<select class="input" id="${id}" name="${name}"><option value="">Sin especificar</option><option>Alta</option><option>Media</option><option>Baja</option></select>`;
  else control = `<input class="input" id="${id}" name="${name}" type="${type}" ${type === "number" ? 'min="0" max="99999999.99" step="0.01"' : 'maxlength="150"'}>`;
  return `<div class="field ${type === "textarea" ? "c12" : "c6"}"><label for="${id}">${label}</label>${control}</div>`;
}
function selectMarkup(name, label, required) {
  return `<div class="field"><label for="obj-${name}">${label}${required ? ' <span class="req">*</span>' : ""}</label><select class="input" id="obj-${name}" name="${name}" ${required ? "required" : ""}><option value="">Seleccionar…</option></select></div>`;
}
function ensureDialog() {
  if (dialog) return;
  dialog = document.createElement("dialog");
  dialog.id = "objectEditor";
  dialog.style.cssText = "width:min(980px,96vw);max-height:92vh;overflow:auto";
  dialog.innerHTML = `
    <form id="objectEditorForm" novalidate style="padding:24px">
      <div class="row-between" style="margin-bottom:18px"><div><div class="crumbs">Colecciones / Objetos</div><h2 id="objectEditorTitle">Nuevo objeto</h2><p class="hint">Los campos marcados con * son obligatorios.</p></div><button class="icon-btn" type="button" data-editor-close aria-label="Cerrar">×</button></div>
      <fieldset><legend>Identificación</legend><div class="grid12">
        <div class="field c8"><label for="obj-nombre">Nombre <span class="req">*</span></label><input class="input" id="obj-nombre" name="nombre" maxlength="150" required></div>
        <div class="field c4"><label for="obj-id_tipo">Tipo </label><select class="input" id="obj-id_tipo" name="id_tipo"><option value="">Seleccionar…</option></select></div>
        <div class="field c6"><label for="obj-id_adquisicion">Adquisición </label><select class="input" id="obj-id_adquisicion" name="id_adquisicion"><option value="">Seleccionar…</option></select></div>
        <div class="field c6"><label for="obj-id_ubicacion">Ubicación actual</label><small class="hint">Para cambiarla, registra un movimiento en Trayectorias y movimientos.</small><select class="input" id="obj-id_ubicacion" name="id_ubicacion"><option value="">Sin asignar</option></select></div>
      </div></fieldset>
      <fieldset><legend>Autoría, tema y procedencia</legend><div class="grid12">
        ${TEXT_FIELDS.slice(0,3).map(fieldMarkup).join("")}
        ${fieldMarkup(TEXT_FIELDS[3])}${fieldMarkup(TEXT_FIELDS[11])}${fieldMarkup(TEXT_FIELDS[12])}
      </div></fieldset>
      <fieldset><legend>Materia prima y técnica</legend><div class="grid12">${TEXT_FIELDS.slice(4,10).map(fieldMarkup).join("")}</div></fieldset>
      <fieldset><legend>Dimensiones (cm)</legend><div class="grid12">${TEXT_FIELDS.slice(13,17).map(fieldMarkup).join("")}</div></fieldset>
      <fieldset><legend>Descripción e inscripción</legend><div class="grid12">${TEXT_FIELDS.slice(10,11).map(fieldMarkup).join("")}${TEXT_FIELDS.slice(17,19).map(fieldMarkup).join("")}</div></fieldset>
      <fieldset><legend>Fotografía del objeto</legend><div class="grid12"><div class="field c12"><label for="obj-image-file">Imagen (JPEG, PNG o WebP)</label><input class="input" id="obj-image-file" type="file" accept="image/jpeg,image/png,image/webp"><small class="hint">Límite predeterminado: 1920 × 1920 px y 15 MiB. Si excede los límites, se solicitará autorización para reducirla.</small><div id="obj-image-status" class="hint" role="status"></div><img id="obj-image-preview" alt="Imagen del objeto" class="hidden" style="max-width:100%;max-height:260px;object-fit:contain;margin-top:12px"></div></div></fieldset>
      <fieldset><legend>Imagen e inventario</legend><div class="grid12">${TEXT_FIELDS.slice(19).map(fieldMarkup).join("")}</div></fieldset>
      <div id="objectEditorError" role="alert" class="err" style="margin:10px 0"></div>
      <div class="actionbar"><span class="hint">Los cambios se guardan en el inventario.</span><div class="right"><button type="button" class="btn btn-danger-outline hidden" id="objectEditorDelete">Dar de baja</button><button type="button" class="btn btn-secondary" data-editor-close>Cancelar</button><button type="submit" class="btn btn-primary" id="objectEditorSave">Guardar objeto</button></div></div>
    </form>`;
  document.body.appendChild(dialog);
  dialog.querySelectorAll("[data-editor-close]").forEach(button => button.addEventListener("click", () => dialog.close()));
  dialog.addEventListener("click", event => { if (event.target === dialog) dialog.close(); });
  $("#objectEditorForm", dialog).addEventListener("submit", saveObject);
  $("#obj-image-file", dialog).addEventListener("change", uploadSelectedImage);
  $("#objectEditorDelete", dialog).addEventListener("click", deleteObject);
}
async function fillSelect(name, items, valueKey, labelFn) {
  const select = $("#obj-" + name, dialog);
  const first = select.options[0];
  select.replaceChildren(first);
  for (const item of items) {
    const option = document.createElement("option");
    option.value = item[valueKey];
    option.textContent = labelFn(item);
    select.appendChild(option);
  }
}
async function loadFormCatalogs() {
  const [types, locations, acquisitions] = await Promise.all([
    catalogOptions("/api/v1/catalogos/tipos"),
    catalogOptions("/api/v1/catalogos/ubicaciones"),
    catalogOptions("/api/v1/catalogos/adquisiciones")
  ]);
  await fillSelect("id_tipo", types, "id_tipo", item => item.nombre);
  await fillSelect("id_ubicacion", locations, "id_ubicacion", item => item.nombre || [item.sala,item.rack,item.contenedor,item.charola,item.almacen,item.caja].filter(Boolean).join(" · ") || "Ubicación " + item.id_ubicacion);
  await fillSelect("id_adquisicion", acquisitions, "id_adquisicion", item => item.nombre);
}
function setFormValue(name, value) {
  const control = $("#obj-" + name, dialog);
  if (control) control.value = value == null ? "" : String(value);
}
function readForm() {
  const form = $("#objectEditorForm", dialog);
  const data = {};
  for (const [name] of TEXT_FIELDS) {
    const control = form.elements.namedItem(name);
    if (!control) continue;
    const value = control.value.trim();
    if (control.type === "number") data[name] = value === "" ? null : Number(value);
    else data[name] = value === "" ? null : value;
  }
  for (const name of ["nombre","id_tipo","id_ubicacion","id_adquisicion"]) {
    const value = form.elements.namedItem(name).value.trim();
    data[name] = value === "" ? null : (name === "nombre" ? value : Number(value));
  }
  return data;
}

async function uploadSelectedImage() {
  const id = dialog?.dataset.objectId, input = $("#obj-image-file", dialog);
  const status = $("#obj-image-status", dialog), file = input?.files?.[0];
  if (!id || !file) { status.textContent = "Guarda primero el objeto para asociar su fotografía."; return; }
  if (!["image/jpeg", "image/png", "image/webp"].includes(file.type)) {
    status.textContent = "Formato no permitido. Usa JPEG, PNG o WebP."; input.value = ""; return;
  }
  const send = async confirmed => {
    const form = new FormData(); form.append("imagen", file);
    if (confirmed) form.append("confirmar_reduccion", "true");
    const row = document.cookie.split("; ").find(v => v.startsWith("intervenciones_csrf="));
    const response = await fetch("/api/v1/objetos/" + encodeURIComponent(id) + "/imagen", {
      method: "POST", credentials: "same-origin", body: form,
      headers: { "X-CSRF-Token": row ? decodeURIComponent(row.split("=").slice(1).join("=")) : "" }
    });
    let payload = {}; try { payload = await response.json(); } catch (_) {}
    if (response.status === 409 && payload.requires_confirmation) {
      const o = payload.original || {}, l = payload.limits || {};
      const accepted = window.confirm("La imagen (" + o.width + " × " + o.height + " px; " + Math.ceil(o.bytes / 1048576) + " MiB) excede el límite (" + l.width + " × " + l.height + " px; " + Math.ceil(l.bytes / 1048576) + " MiB). ¿Autorizas reducirla? El original excedido no se conservará.");
      if (accepted) return send(true);
      status.textContent = "Carga cancelada. No se guardó la imagen."; return;
    }
    if (!response.ok) throw new Error(payload?.error?.message || "No fue posible cargar la imagen.");
    status.textContent = payload.data?.message || "Imagen guardada.";
    const preview = $("#obj-image-preview", dialog);
    preview.src = "/api/v1/objetos/" + encodeURIComponent(id) + "/imagen?v=" + Date.now();
    preview.classList.remove("hidden"); input.value = "";
  };
  status.textContent = "Validando y guardando imagen…";
  try { await send(false); } catch (error) { status.textContent = error.message; }
}

async function openEditor(id = null) {
  if (activeRole !== "edicion" && activeRole !== "administrador") {
    notify("Tu rol tiene permisos de consulta.");
    return;
  }
  ensureDialog();
  const form = $("#objectEditorForm", dialog);
  dialog.dataset.objectId = id === null ? "" : String(id);
  form.reset();
  $("#obj-image-status", dialog).textContent = "";
  $("#obj-image-preview", dialog).classList.add("hidden");
  $("#obj-image-preview", dialog).removeAttribute("src");
  $("#obj-image-file", dialog).disabled = id === null;
  $("#obj-id_ubicacion", dialog).disabled = id !== null;
  $("#objectEditorError", dialog).textContent = "";
  $("#objectEditorTitle", dialog).textContent = id ? "Editar objeto #" + id : "Registrar objeto";
  $("#objectEditorSave", dialog).disabled = true;
  $("#objectEditorDelete", dialog).classList.toggle("hidden", id === null);
  try {
    await loadFormCatalogs();
    if (id !== null) {
      const payload = await api("/api/v1/objetos/" + encodeURIComponent(id));
      const item = payload?.data || {};
      for (const [name] of TEXT_FIELDS) setFormValue(name, item[name]);
      for (const name of ["nombre","id_tipo","id_ubicacion","id_adquisicion"]) setFormValue(name, item[name]);

      // Recupera la fotografía persistida al abrir un objeto existente.
      const preview = $("#obj-image-preview", dialog);
      preview.onload = () => preview.classList.remove("hidden");
      preview.onerror = () => {
        preview.classList.add("hidden");
        preview.removeAttribute("src");
      };
      preview.src = "/api/v1/objetos/" + encodeURIComponent(id) + "/imagen?v=" + Date.now();
    }
    $("#objectEditorSave", dialog).disabled = false;
    dialog.showModal();
    $("#obj-nombre", dialog).focus();
  } catch (error) {
    notify(error.message);
  }
}
async function deleteObject() {
  const id = dialog.dataset.objectId || "";
  if (!id || busy) return;
  if (!window.confirm("¿Dar de baja este objeto? Dejará de aparecer en el catálogo, pero se conservarán sus registros de trayectoria.")) return;
  busy = true;
  const button = $("#objectEditorDelete", dialog);
  button.disabled = true;
  button.textContent = "Dando de baja…";
  try {
    await api("/api/v1/objetos/" + encodeURIComponent(id), { method: "DELETE" });
    dialog.close();
    dialog.dataset.objectId = "";
    notify("Objeto dado de baja.");
    document.dispatchEvent(new CustomEvent("objects:changed"));
  } catch (error) {
    $("#objectEditorError", dialog).textContent = error.message;
  } finally {
    busy = false;
    button.disabled = false;
    button.textContent = "Dar de baja";
  }
}
async function saveObject(event) {
  event.preventDefault();
  if (busy) return;
  const form = event.currentTarget;
  if (!form.reportValidity()) return;
  const data = readForm();
  for (const [name, value] of Object.entries(data)) {
    if (["largo_alto","ancho","espesor","diametro"].includes(name) && value !== null && (!Number.isFinite(value) || value < 0 || value > 99999999.99)) {
      $("#objectEditorError", dialog).textContent = "Revisa las dimensiones: deben ser positivas y tener hasta dos decimales.";
      return;
    }
  }
  const id = dialog.dataset.objectId || "";
  const button = $("#objectEditorSave", dialog);
  busy = true;
  button.disabled = true;
  button.textContent = "Guardando…";
  try {
    await api(id ? "/api/v1/objetos/" + encodeURIComponent(id) : "/api/v1/objetos", {
      method: id ? "PUT" : "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(data)
    });
    dialog.close();
    dialog.dataset.objectId = "";
    notify(id ? "Objeto actualizado." : "Objeto registrado.");
    document.dispatchEvent(new CustomEvent("objects:changed"));
  } catch (error) {
    $("#objectEditorError", dialog).textContent = error.message;
  } finally {
    busy = false;
    button.disabled = false;
    button.textContent = "Guardar objeto";
  }
}
export function initObjectEditor(role = "consulta") {
  activeRole = role;
  ensureDialog();
}
export function createObject() {
  if (dialog) dialog.dataset.objectId = "";
  openEditor();
}
export function editObject(id) {
  if (dialog) dialog.dataset.objectId = String(id);
  openEditor(id);
}

export async function removeObject(id) {
  if (activeRole !== "edicion" && activeRole !== "administrador") {
    notify("Tu rol tiene permisos de consulta.");
    return;
  }
  if (!window.confirm("¿Dar de baja el objeto #" + id + "? Dejará de aparecer en el catálogo, pero se conservarán sus registros de trayectoria.")) return;
  try {
    await api("/api/v1/objetos/" + encodeURIComponent(id), { method: "DELETE" });
    notify("Objeto eliminado.");
    document.dispatchEvent(new CustomEvent("objects:changed"));
  } catch (error) {
    notify(error.message);
  }
}
