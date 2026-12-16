'use strict';

const $ = (selector, root = document) => root.querySelector(selector);
let initialized = false;
let activeRole = 'consulta';
let editingID = null;

function canEdit() {
  return activeRole === 'edicion' || activeRole === 'administrador';
}
function csrfToken() {
  const row = document.cookie.split('; ').find(value => value.startsWith('intervenciones_csrf='));
  return row ? decodeURIComponent(row.split('=').slice(1).join('=')) : '';
}
function escapeHTML(value) {
  return String(value ?? '').replace(/[&<>"']/g, c => ({
    '&':'&amp;', '<':'&lt;', '>':'&gt;', '"':'&quot;', "'":'&#39;'
  })[c]);
}
function notify(message) {
  const toast = $('#toast');
  if (!toast) return;
  toast.textContent = message;
  toast.classList.add('on');
  window.setTimeout(() => toast.classList.remove('on'), 2800);
}
async function api(path, options = {}) {
  const headers = { Accept: 'application/json', ...(options.headers || {}) };
  if (options.method && options.method !== 'GET') headers['X-CSRF-Token'] = csrfToken();
  const response = await fetch(path, {
    credentials: 'same-origin', cache: 'no-store', ...options, headers
  });
  if (response.status === 204) return null;
  let payload = null;
  try { payload = await response.json(); } catch (_) {}
  if (!response.ok) {
    if (response.status === 401) document.dispatchEvent(new CustomEvent('auth:expired'));
    throw new Error(payload?.error?.message || 'No fue posible completar la operación.');
  }
  return payload;
}
async function loadTypes() {
  const body = $('#types-tbody');
  body.innerHTML = '<tr><td colspan="3" class="tc">Consultando tipos…</td></tr>';
  try {
    const payload = await api('/api/v1/catalogos/tipos');
    const items = Array.isArray(payload?.data) ? payload.data : [];
    if (!items.length) {
      body.innerHTML = '<tr><td colspan="3" class="tc" style="height:80px;color:var(--muted)">Aún no hay tipos registrados. Crea el primero con “Nuevo tipo”.</td></tr>';
    } else {
      body.innerHTML = items.map(item => `<tr>
        <td class="tr">${escapeHTML(item.id_tipo)}</td>
        <td class="tl">${escapeHTML(item.nombre)}</td>
        <td class="tc">${canEdit() ? `<button class="btn btn-secondary btn-sm" type="button" data-type-edit="${escapeHTML(item.id_tipo)}">Editar</button> <button class="btn btn-danger-outline btn-sm" type="button" data-type-delete="${escapeHTML(item.id_tipo)}">Eliminar</button>` : '—'}</td>
      </tr>`).join('');
    }
    $('#types-count').textContent = `${items.length} tipo${items.length === 1 ? '' : 's'} registrados`;
  } catch (error) {
    body.innerHTML = `<tr><td colspan="3" class="tc" style="color:var(--danger)">${escapeHTML(error.message)} <button class="link" id="types-retry" type="button">Reintentar</button></td></tr>`;
    $('#types-count').textContent = 'No se pudo cargar el catálogo';
    $('#types-retry')?.addEventListener('click', loadTypes);
  }
}
function ensureDialog() {
  if ($('#type-editor')) return;
  const dialog = document.createElement('dialog');
  dialog.id = 'type-editor';
  dialog.style.cssText = 'width:min(480px,94vw);max-height:90vh;overflow:auto;padding:24px;border:1px solid var(--border);border-radius:14px;background:var(--surface);color:var(--text)';
  dialog.innerHTML = `
    <form id="type-form">
      <div class="row-between" style="margin-bottom:18px"><div><div class="crumbs">Catálogos / Tipos</div><h2 id="type-editor-title">Nuevo tipo</h2></div><button class="icon-btn" type="button" data-type-close aria-label="Cerrar">×</button></div>
      <div class="field"><label for="type-name">Nombre del tipo <span class="req">*</span></label><input class="input" id="type-name" name="nombre" maxlength="100" required autocomplete="off"></div>
      <p id="type-error" class="err" role="alert"></p>
      <div class="actionbar"><div class="right"><button class="btn btn-secondary" type="button" data-type-close>Cancelar</button><button class="btn btn-primary" id="type-save" type="submit">Guardar tipo</button></div></div>
    </form>`;
  document.body.appendChild(dialog);
  dialog.querySelectorAll('[data-type-close]').forEach(button => button.addEventListener('click', () => dialog.close()));
  dialog.addEventListener('click', event => { if (event.target === dialog) dialog.close(); });
  $('#type-form', dialog).addEventListener('submit', saveType);
}
function openTypeEditor(id = null, name = '') {
  if (!canEdit()) return;
  ensureDialog();
  editingID = id;
  $('#type-editor-title').textContent = id === null ? 'Nuevo tipo' : 'Editar tipo';
  $('#type-name').value = name;
  $('#type-error').textContent = '';
  $('#type-save').disabled = false;
  $('#type-editor').showModal();
  $('#type-name').focus();
}
async function saveType(event) {
  event.preventDefault();
  const name = $('#type-name').value.trim();
  if (!name) {
    $('#type-error').textContent = 'Escribe el nombre del tipo.';
    return;
  }
  const button = $('#type-save');
  button.disabled = true;
  button.textContent = 'Guardando…';
  try {
    await api(editingID === null ? '/api/v1/catalogos/tipos' : '/api/v1/catalogos/tipos/' + encodeURIComponent(editingID), {
      method: editingID === null ? 'POST' : 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ nombre: name })
    });
    $('#type-editor').close();
    notify(editingID === null ? 'Tipo creado.' : 'Tipo actualizado.');
    await loadTypes();
    document.dispatchEvent(new CustomEvent('types:changed'));
  } catch (error) {
    $('#type-error').textContent = error.message;
  } finally {
    button.disabled = false;
    button.textContent = 'Guardar tipo';
  }
}
async function deleteType(id) {
  if (!window.confirm('¿Eliminar el tipo #' + id + '? Si ya está asignado a objetos, la base de datos impedirá eliminarlo.')) return;
  try {
    await api('/api/v1/catalogos/tipos/' + encodeURIComponent(id), { method: 'DELETE' });
    notify('Tipo eliminado.');
    await loadTypes();
    document.dispatchEvent(new CustomEvent('types:changed'));
  } catch (error) {
    notify(error.message);
  }
}
export function setTypesRole(role = 'consulta') {
  activeRole = role;
  const create = $('#types-create');
  if (create) create.hidden = !canEdit();
}
export function initTypes(role = activeRole) {
  setTypesRole(role);
  if (initialized) return;
  initialized = true;
  $('#types-create').addEventListener('click', () => openTypeEditor());
  $('#types-reload').addEventListener('click', loadTypes);
  $('#types-tbody').addEventListener('click', event => {
    const edit = event.target.closest('[data-type-edit]');
    const remove = event.target.closest('[data-type-delete]');
    if (edit) {
      const row = edit.closest('tr');
      openTypeEditor(edit.dataset.typeEdit, row?.children[1]?.textContent || '');
    }
    if (remove) deleteType(remove.dataset.typeDelete);
  });
  loadTypes();
}
export function showTypes() {
  if (!initialized) initTypes(activeRole);
  loadTypes();
}
