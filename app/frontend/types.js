'use strict';
import { catalogRequest, createCatalogForm, notify, renderCatalogTable } from './catalog-components.js';

const $ = (selector, root = document) => root.querySelector(selector);
let initialized = false;
let activeRole = 'consulta';
let items = [];
const canEdit = () => activeRole === 'edicion' || activeRole === 'administrador';

const form = createCatalogForm({
  id: 'type-editor',
  breadcrumb: 'Catálogos / Tipos',
  titleNew: 'Nuevo tipo',
  titleEdit: 'Editar tipo',
  saveLabel: 'Guardar tipo',
  fields: [{ name: 'nombre', label: 'Nombre del tipo', required: true, maxLength: 100 }],
  async onSave(values, item) {
    await catalogRequest(item
      ? '/api/v1/catalogos/tipos/' + encodeURIComponent(item.id_tipo)
      : '/api/v1/catalogos/tipos', {
      method: item ? 'PUT' : 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(values)
    });
    notify(item ? 'Tipo actualizado.' : 'Tipo creado.');
    await loadTypes();
    document.dispatchEvent(new CustomEvent('types:changed'));
  }
});

function render() {
  renderCatalogTable({
    tbody: $('#types-tbody'),
    items,
    columns: [
      { key: 'id_tipo', className: 'tr' },
      { key: 'nombre', className: 'tl' }
    ],
    actions: [
      { key: 'edit', label: 'Editar', className: 'btn btn-secondary btn-sm', idKey: 'id_tipo' },
      { key: 'delete', label: 'Eliminar', className: 'btn btn-danger-outline btn-sm', idKey: 'id_tipo' }
    ],
    canEdit: canEdit(),
    colspan: 3,
    emptyMessage: 'Aún no hay tipos registrados. Crea el primero con “Nuevo tipo”.'
  });
  $('#types-count').textContent = `${items.length} tipo${items.length === 1 ? '' : 's'} registrados`;
}

async function loadTypes() {
  const body = $('#types-tbody');
  body.innerHTML = '<tr><td colspan="3" class="tc">Consultando tipos…</td></tr>';
  try {
    const payload = await catalogRequest('/api/v1/catalogos/tipos');
    items = Array.isArray(payload?.data) ? payload.data : [];
    render();
  } catch (error) {
    items = [];
    body.innerHTML = '';
    const row = document.createElement('tr');
    const cell = document.createElement('td');
    cell.colSpan = 3;
    cell.className = 'tc';
    cell.textContent = error.message + ' ';
    const retry = document.createElement('button');
    retry.type = 'button';
    retry.className = 'link';
    retry.textContent = 'Reintentar';
    retry.addEventListener('click', loadTypes);
    cell.appendChild(retry);
    row.appendChild(cell);
    body.appendChild(row);
    $('#types-count').textContent = 'No se pudo cargar el catálogo';
  }
}

async function deleteType(id) {
  const item = items.find(value => String(value.id_tipo) === String(id));
  if (!item || !window.confirm(`¿Eliminar el tipo “${item.nombre}”? Si ya está asignado a objetos, no podrá eliminarse.`)) return;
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
  $('#types-create').addEventListener('click', () => { if (canEdit()) form.open(); });
  $('#types-reload').addEventListener('click', loadTypes);
  $('#types-tbody').addEventListener('click', event => {
    const button = event.target.closest('[data-catalog-action]');
    if (!button) return;
    const item = items.find(value => String(value.id_tipo) === button.dataset.catalogId);
    if (!item) return;
    if (button.dataset.catalogAction === 'edit' && canEdit()) form.open(item);
    if (button.dataset.catalogAction === 'delete' && canEdit()) deleteType(item.id_tipo);
  });
  loadTypes();
}

export function showTypes() {
  if (!initialized) initTypes(activeRole);
  else loadTypes();
}
