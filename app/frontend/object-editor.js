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

function csrfToken() {
  const row = document.cookie.split("; ").find(value => value.startsWith("intervenciones_csrf="));
  return row ? decodeURIComponent(row.split("=").slice(1).join("=")) : "";
}
function escapeHTML(value) {
  return String(value ?? "").replace(/[&<>"']/g, c => ({
    "&":"&amp;", "<":"&lt;", ">":"&gt;", '"':"&quot;", "'":"&#39;"
  })[c]);
}
function notify(message) {
  const toast = $("#toast");
  if (!toast) return;
  toast.textContent = message;
  toast.classList.add("on");
  window.setTimeout(() => toast.classList.remove("on"), 2800);
}
async function api(path, options = {}) {
  const headers = { Accept: "application/json", ...(options.headers || {}) };
  if (options.method && options.method !== "GET") headers["X-CSRF-Token"] = csrfToken();
  const response = await fetch(path, {
    credentials: "same-origin", cache: "no-store", ...options, headers
  });
  if (response.status === 204) return null;
  let payload = null;
  try { payload = await response.json(); } catch (_) {}
  if (!response.ok) {
    if (response.status === 401) document.dispatchEvent(new CustomEvent("auth:expired"));
    throw new Error(payload?.error?.message || "No fue posible completar la operación.");
  }
  return payload;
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
        <div class="field c6"><label for="obj-id_ubicacion">Ubicación actual</label><select class="input" id="obj-id_ubicacion" name="id_ubicacion"><option value="">Sin asignar</option></select></div>
      </div></fieldset>
      <fieldset><legend>Autoría, tema y procedencia</legend><div class="grid12">
        ${TEXT_FIELDS.slice(0,3).map(fieldMarkup).join("")}
        ${fieldMarkup(TEXT_FIELDS[3])}${fieldMarkup(TEXT_FIELDS[11])}${fieldMarkup(TEXT_FIELDS[12])}
      </div></fieldset>
      <fieldset><legend>Materia prima y técnica</legend><div class="grid12">${TEXT_FIELDS.slice(4,10).map(fieldMarkup).join("")}</div></fieldset>
      <fieldset><legend>Dimensiones (cm)</legend><div class="grid12">${TEXT_FIELDS.slice(13,17).map(fieldMarkup).join("")}</div></fieldset>
      <fieldset><legend>Descripción e inscripción</legend><div class="grid12">${TEXT_FIELDS.slice(10,11).map(fieldMarkup).join("")}${TEXT_FIELDS.slice(17,19).map(fieldMarkup).join("")}</div></fieldset>
      <fieldset><legend>Imagen e inventario</legend><div class="grid12">${TEXT_FIELDS.slice(19).map(fieldMarkup).join("")}</div></fieldset>
      <div id="objectEditorError" role="alert" class="err" style="margin:10px 0"></div>
      <div class="actionbar"><span class="hint">Los cambios se guardan en el inventario.</span><div class="right"><button type="button" class="btn btn-danger-outline hidden" id="objectEditorDelete">Eliminar objeto</button><button type="button" class="btn btn-secondary" data-editor-close>Cancelar</button><button type="submit" class="btn btn-primary" id="objectEditorSave">Guardar objeto</button></div></div>
    </form>`;
  document.body.appendChild(dialog);
  dialog.querySelectorAll("[data-editor-close]").forEach(button => button.addEventListener("click", () => dialog.close()));
  dialog.addEventListener("click", event => { if (event.target === dialog) dialog.close(); });
  $("#objectEditorForm", dialog).addEventListener("submit", saveObject);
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
async function openEditor(id = null) {
  if (activeRole !== "edicion" && activeRole !== "administrador") {
    notify("Tu rol tiene permisos de consulta.");
    return;
  }
  ensureDialog();
  const form = $("#objectEditorForm", dialog);
  dialog.dataset.objectId = id === null ? "" : String(id);
  form.reset();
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
  if (!window.confirm("¿Eliminar definitivamente este objeto? La operación solo será posible si no tiene registros de trayectoria ni otras referencias.")) return;
  busy = true;
  const button = $("#objectEditorDelete", dialog);
  button.disabled = true;
  button.textContent = "Eliminando…";
  try {
    await api("/api/v1/objetos/" + encodeURIComponent(id), { method: "DELETE" });
    dialog.close();
    dialog.dataset.objectId = "";
    notify("Objeto eliminado.");
    document.dispatchEvent(new CustomEvent("objects:changed"));
  } catch (error) {
    $("#objectEditorError", dialog).textContent = error.message;
  } finally {
    busy = false;
    button.disabled = false;
    button.textContent = "Eliminar objeto";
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
  if (!window.confirm("¿Eliminar definitivamente el objeto #" + id + "? Solo será posible si no conserva registros de trayectoria ni otras referencias.")) return;
  try {
    await api("/api/v1/objetos/" + encodeURIComponent(id), { method: "DELETE" });
    notify("Objeto eliminado.");
    document.dispatchEvent(new CustomEvent("objects:changed"));
  } catch (error) {
    notify(error.message);
  }
}
