'use strict';
import { catalogRequest, createCatalogForm, notify, renderCatalogTable } from './catalog-components.js';

const $ = (selector, root = document) => root.querySelector(selector);
let initialized = false;
let activeRole = 'consulta';
let items = [];
const canEdit = () => activeRole === 'edicion' || activeRole === 'administrador';

const form = createCatalogForm({
  id: 'acquisition-editor',
  breadcrumb: 'Catálogos / Adquisiciones',
  titleNew: 'Nueva adquisición',
  titleEdit: 'Editar adquisición',
  saveLabel: 'Guardar adquisición',
  fields: [{ name: 'nombre', label: 'Nombre de la adquisición', required: true, maxLength: 100 }],
  async onSave(values, item) {
    await catalogRequest(item
      ? '/api/v1/catalogos/adquisiciones/' + encodeURIComponent(item.id_adquisicion)
      : '/api/v1/catalogos/adquisiciones', {
      method: item ? 'PUT' : 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(values)
    });
    notify(item ? 'Adquisición actualizada.' : 'Adquisición creada.');
    await loadAcquisitions();
    document.dispatchEvent(new CustomEvent('acquisitions:changed'));
  }
});

function render() {
  renderCatalogTable({
    tbody: $('#acquisitions-tbody'),
    items,
    columns: [
      { key: 'id_adquisicion', className: 'tr' },
      { key: 'nombre', className: 'tl' }
    ],
    actions: [
      { key: 'edit', label: 'Editar', className: 'btn btn-secondary btn-sm', idKey: 'id_adquisicion' },
      { key: 'delete', label: 'Eliminar', className: 'btn btn-danger-outline btn-sm', idKey: 'id_adquisicion' }
    ],
    canEdit: canEdit(),
    colspan: 3,
    emptyMessage: 'Aún no hay adquisiciones registradas. Crea la primera con “Nueva adquisición”.'
  });
  $('#acquisitions-count').textContent = items.length + ' adquisición' + (items.length === 1 ? '' : 'es') + ' registradas';
}

async function loadAcquisitions() {
  const body = $('#acquisitions-tbody');
  body.innerHTML = '<tr><td colspan="3" class="tc">Consultando adquisiciones…</td></tr>';
  try {
    const payload = await catalogRequest('/api/v1/catalogos/adquisiciones');
    items = Array.isArray(payload?.data) ? payload.data : [];
    render();
  } catch (error) {
    items = [];
    body.replaceChildren();
    const row = document.createElement('tr');
    const cell = document.createElement('td');
    cell.colSpan = 3;
    cell.className = 'tc';
    cell.textContent = error.message + ' ';
    const retry = document.createElement('button');
    retry.type = 'button';
    retry.className = 'link';
    retry.textContent = 'Reintentar';
    retry.addEventListener('click', loadAcquisitions);
    cell.appendChild(retry);
    row.appendChild(cell);
    body.appendChild(row);
    $('#acquisitions-count').textContent = 'No se pudo cargar el catálogo';
  }
}

async function deleteAcquisition(id) {
  const item = items.find(value => String(value.id_adquisicion) === String(id));
  if (!item || !window.confirm('¿Eliminar la adquisición “' + item.nombre + '”? Si está asignada a objetos, no podrá eliminarse.')) return;
  try {
    await catalogRequest('/api/v1/catalogos/adquisiciones/' + encodeURIComponent(id), { method: 'DELETE' });
    notify('Adquisición eliminada.');
    await loadAcquisitions();
    document.dispatchEvent(new CustomEvent('acquisitions:changed'));
  } catch (error) {
    notify(error.message);
  }
}

export function setAcquisitionsRole(role = 'consulta') {
  activeRole = role;
  const create = $('#acquisitions-create');
  if (create) create.hidden = !canEdit();
}

export function initAcquisitions(role = activeRole) {
  setAcquisitionsRole(role);
  if (initialized) return;
  initialized = true;
  $('#acquisitions-create').addEventListener('click', () => { if (canEdit()) form.open(); });
  $('#acquisitions-reload').addEventListener('click', loadAcquisitions);
  $('#acquisitions-search').addEventListener('input', () => {
    const query = $('#acquisitions-search').value.trim().toLocaleLowerCase();
    const filtered = items.filter(item => item.nombre.toLocaleLowerCase().includes(query));
    renderCatalogTable({
      tbody: $('#acquisitions-tbody'),
      items: filtered,
      columns: [
        { key: 'id_adquisicion', className: 'tr' },
        { key: 'nombre', className: 'tl' }
      ],
      actions: [
        { key: 'edit', label: 'Editar', className: 'btn btn-secondary btn-sm', idKey: 'id_adquisicion' },
        { key: 'delete', label: 'Eliminar', className: 'btn btn-danger-outline btn-sm', idKey: 'id_adquisicion' }
      ],
      canEdit: canEdit(),
      colspan: 3,
      emptyMessage: 'No hay adquisiciones que coincidan con la búsqueda.'
    });
    $('#acquisitions-count').textContent = filtered.length + ' de ' + items.length + ' adquisiciones';
  });
  $('#acquisitions-tbody').addEventListener('click', event => {
    const button = event.target.closest('[data-catalog-action]');
    if (!button) return;
    const item = items.find(value => String(value.id_adquisicion) === button.dataset.catalogId);
    if (!item) return;
    if (button.dataset.catalogAction === 'edit' && canEdit()) form.open(item);
    if (button.dataset.catalogAction === 'delete' && canEdit()) deleteAcquisition(item.id_adquisicion);
  });
  loadAcquisitions();
}

export function showAcquisitions() {
  if (!initialized) initAcquisitions(activeRole);
  else loadAcquisitions();
}
