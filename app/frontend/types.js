import { catalogRequest, createCatalogForm, notify, renderCatalogTable } from './catalog-components.js';

const $ = (selector, root = document) => root.querySelector(selector);
let initialized = false;
let activeRole = 'consulta';
let items = [];
let editor;

function canEdit() {
  return activeRole === 'edicion' || activeRole === 'administrador';
}

async function loadTypes() {
  const body = $('#types-tbody');
  body.innerHTML = '<tr><td colspan="3" class="tc">Consultando tipos…</td></tr>';
  try {
    const payload = await catalogRequest('/api/v1/catalogos/tipos');
    items = Array.isArray(payload?.data) ? payload.data : [];
    renderCatalogTable({
      tbody: body,
      items,
      columns: [
        { key: 'id_tipo', className: 'tr' },
        { key: 'nombre', className: 'tl' }
      ],
      actions: [
        { key: 'edit', idKey: 'id_tipo', label: 'Editar' },
        { key: 'delete', idKey: 'id_tipo', label: 'Eliminar', className: 'btn btn-danger-outline btn-sm' }
      ],
      canEdit: canEdit(),
      emptyMessage: 'Aún no hay tipos registrados. Crea el primero con “Nuevo tipo”.'
    });
    $('#types-count').textContent = items.length + ' tipo' + (items.length === 1 ? '' : 's') + ' registrados';
  } catch (error) {
    body.innerHTML = '';
    const row = document.createElement('tr');
    const cell = document.createElement('td');
    cell.colSpan = 3;
    cell.className = 'tc';
    cell.textContent = error.message + ' ';
    const retry = document.createElement('button');
    retry.className = 'link';
    retry.type = 'button';
    retry.textContent = 'Reintentar';
    retry.addEventListener('click', loadTypes);
    cell.appendChild(retry);
    row.appendChild(cell);
    body.appendChild(row);
    $('#types-count').textContent = 'No se pudo cargar el catálogo';
  }
}

async function saveType(values, item) {
  const id = item?.id_tipo;
  await catalogRequest(id ? '/api/v1/catalogos/tipos/' + encodeURIComponent(id) : '/api/v1/catalogos/tipos', {
    method: id ? 'PUT' : 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ nombre: values.nombre })
  });
  notify(id ? 'Tipo actualizado.' : 'Tipo creado.');
  await loadTypes();
  document.dispatchEvent(new CustomEvent('types:changed'));
}

async function deleteType(id) {
  const item = items.find(value => String(value.id_tipo) === String(id));
  if (!item || !window.confirm('¿Eliminar el tipo “' + item.nombre + '”? Si ya está asignado a objetos, no podrá eliminarse.')) return;
  try {
    await catalogRequest('/api/v1/catalogos/tipos/' + encodeURIComponent(id), { method: 'DELETE' });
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
  editor = createCatalogForm({
    id: 'type-editor',
    breadcrumb: 'Catálogos / Tipos',
    titleNew: 'Nuevo tipo',
    titleEdit: 'Editar tipo',
    saveLabel: 'Guardar tipo',
    fields: [{ name: 'nombre', label: 'Nombre del tipo', required: true, maxLength: 100, autocomplete: 'off' }],
    onSave: saveType
  });
  $('#types-create').addEventListener('click', () => editor.open());
  $('#types-reload').addEventListener('click', loadTypes);
  $('#types-tbody').addEventListener('click', event => {
    const button = event.target.closest('[data-catalog-action]');
    if (!button) return;
    const { catalogAction, catalogId } = button.dataset;
    if (catalogAction === 'edit') {
      const item = items.find(value => String(value.id_tipo) === catalogId);
      if (item) editor.open(item);
    }
    if (catalogAction === 'delete') deleteType(catalogId);
  });
  loadTypes();
}

export function showTypes() {
  if (!initialized) initTypes(activeRole);
  loadTypes();
}
