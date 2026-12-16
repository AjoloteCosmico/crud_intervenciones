'use strict';
import { catalogRequest, createCatalogForm, notify, renderCatalogTable } from './catalog-components.js';

const $ = (selector, root = document) => root.querySelector(selector);
let initialized = false;
let activeRole = 'consulta';
let items = [];
const canEdit = () => activeRole === 'edicion' || activeRole === 'administrador';

const fields = [
  { name: 'almacen', label: 'Almacén', maxLength: 100 },
  { name: 'sala', label: 'Sala', maxLength: 100 },
  { name: 'rack', label: 'Rack', maxLength: 50 },
  { name: 'contenedor', label: 'Contenedor', maxLength: 50 },
  { name: 'charola', label: 'Charola', maxLength: 50 },
  { name: 'caja', label: 'Caja', maxLength: 50 }
];

const form = createCatalogForm({
  id: 'location-editor',
  breadcrumb: 'Catálogos / Ubicaciones',
  titleNew: 'Nueva ubicación',
  titleEdit: 'Editar ubicación',
  saveLabel: 'Guardar ubicación',
  fields,
  async onSave(values, item) {
    const hasValue = Object.values(values).some(value => value !== '');
    if (!hasValue) throw new Error('Captura al menos un dato para identificar la ubicación.');
    await catalogRequest(item
      ? '/api/v1/catalogos/ubicaciones/' + encodeURIComponent(item.id_ubicacion)
      : '/api/v1/catalogos/ubicaciones', {
      method: item ? 'PUT' : 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(values)
    });
    notify(item ? 'Ubicación actualizada.' : 'Ubicación creada.');
    await loadLocations();
    document.dispatchEvent(new CustomEvent('locations:changed'));
  }
});

function locationLabel(item) {
  return [
    item.almacen,
    item.sala,
    item.rack ? 'Rack ' + item.rack : '',
    item.contenedor ? 'Contenedor ' + item.contenedor : '',
    item.charola ? 'Charola ' + item.charola : '',
    item.caja ? 'Caja ' + item.caja : ''
  ].filter(Boolean).join(' · ');
}

function render() {
  renderCatalogTable({
    tbody: $('#locations-tbody'),
    items,
    columns: [
      { key: 'id_ubicacion', className: 'tr' },
      { value: locationLabel, className: 'tl' },
      { key: 'almacen', className: 'tl' },
      { key: 'sala', className: 'tl' },
      { value: item => item.rack ? 'Rack ' + item.rack : '—', className: 'tl' },
      { value: item => item.contenedor ? 'Contenedor ' + item.contenedor : '—', className: 'tl' },
      { value: item => item.charola ? 'Charola ' + item.charola : '—', className: 'tl' },
      { value: item => item.caja ? 'Caja ' + item.caja : '—', className: 'tl' }
    ],
    actions: [
      { key: 'edit', label: 'Editar', className: 'btn btn-secondary btn-sm', idKey: 'id_ubicacion' },
      { key: 'delete', label: 'Eliminar', className: 'btn btn-danger-outline btn-sm', idKey: 'id_ubicacion' }
    ],
    canEdit: canEdit(),
    colspan: 9,
    emptyMessage: 'Aún no hay ubicaciones registradas. Crea la primera con “Nueva ubicación”.'
  });
  $('#locations-count').textContent = `${items.length} ubicaci${items.length === 1 ? 'ón' : 'ones'} registradas`;
}

async function loadLocations() {
  const body = $('#locations-tbody');
  body.innerHTML = '<tr><td colspan="9" class="tc">Consultando ubicaciones…</td></tr>';
  try {
    const payload = await catalogRequest('/api/v1/catalogos/ubicaciones');
    items = Array.isArray(payload?.data) ? payload.data : [];
    render();
  } catch (error) {
    items = [];
    body.innerHTML = '';
    const row = document.createElement('tr');
    const cell = document.createElement('td');
    cell.colSpan = 9;
    cell.className = 'tc';
    cell.textContent = error.message + ' ';
    const retry = document.createElement('button');
    retry.type = 'button';
    retry.className = 'link';
    retry.textContent = 'Reintentar';
    retry.addEventListener('click', loadLocations);
    cell.appendChild(retry);
    row.appendChild(cell);
    body.appendChild(row);
    $('#locations-count').textContent = 'No se pudo cargar el catálogo';
  }
}

async function deleteLocation(id) {
  const item = items.find(value => String(value.id_ubicacion) === String(id));
  if (!item || !window.confirm(`¿Eliminar la ubicación “${locationLabel(item)}”? Si está asignada a objetos, no podrá eliminarse.`)) return;
  try {
    await catalogRequest('/api/v1/catalogos/ubicaciones/' + encodeURIComponent(id), { method: 'DELETE' });
    notify('Ubicación eliminada.');
    await loadLocations();
    document.dispatchEvent(new CustomEvent('locations:changed'));
  } catch (error) {
    notify(error.message);
  }
}

export function setLocationsRole(role = 'consulta') {
  activeRole = role;
  const create = $('#locations-create');
  if (create) create.hidden = !canEdit();
}

export function initLocations(role = activeRole) {
  setLocationsRole(role);
  if (initialized) return;
  initialized = true;
  $('#locations-create').addEventListener('click', () => { if (canEdit()) form.open(); });
  $('#locations-reload').addEventListener('click', loadLocations);
  $('#locations-search').addEventListener('input', () => {
    const query = $('#locations-search').value.trim().toLocaleLowerCase();
    const filtered = items.filter(item => locationLabel(item).toLocaleLowerCase().includes(query));
    renderCatalogTable({
      tbody: $('#locations-tbody'), items: filtered,
      columns: [
        { key: 'id_ubicacion', className: 'tr' },
        { value: locationLabel, className: 'tl' },
        { key: 'almacen', className: 'tl' },
        { key: 'sala', className: 'tl' },
        { value: item => item.rack ? 'Rack ' + item.rack : '—', className: 'tl' },
        { value: item => item.contenedor ? 'Contenedor ' + item.contenedor : '—', className: 'tl' },
        { value: item => item.charola ? 'Charola ' + item.charola : '—', className: 'tl' },
        { value: item => item.caja ? 'Caja ' + item.caja : '—', className: 'tl' }
      ],
      actions: [
        { key: 'edit', label: 'Editar', className: 'btn btn-secondary btn-sm', idKey: 'id_ubicacion' },
        { key: 'delete', label: 'Eliminar', className: 'btn btn-danger-outline btn-sm', idKey: 'id_ubicacion' }
      ],
      canEdit: canEdit(), colspan: 9,
      emptyMessage: 'No hay ubicaciones que coincidan con la búsqueda.'
    });
  });
  $('#locations-tbody').addEventListener('click', event => {
    const button = event.target.closest('[data-catalog-action]');
    if (!button) return;
    const item = items.find(value => String(value.id_ubicacion) === button.dataset.catalogId);
    if (!item) return;
    if (button.dataset.catalogAction === 'edit' && canEdit()) form.open(item);
    if (button.dataset.catalogAction === 'delete' && canEdit()) deleteLocation(item.id_ubicacion);
  });
  loadLocations();
}

export function showLocations() {
  if (!initialized) initLocations(activeRole);
  else loadLocations();
}
