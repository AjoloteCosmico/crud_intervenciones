import { catalogRequest, createCatalogForm, notify, renderCatalogTable } from './catalog-components.js';

const $ = (selector, root = document) => root.querySelector(selector);
const FIELDS = [
  { name: 'sala', label: 'Sala', maxLength: 100 },
  { name: 'rack', label: 'Rack', maxLength: 50 },
  { name: 'contenedor', label: 'Contenedor', maxLength: 50 },
  { name: 'charola', label: 'Charola', maxLength: 50 },
  { name: 'almacen', label: 'Almacén', maxLength: 100 },
  { name: 'caja', label: 'Caja', maxLength: 50 }
];
let initialized = false;
let activeRole = 'consulta';
let items = [];
let editor;

function canEdit() {
  return activeRole === 'edicion' || activeRole === 'administrador';
}

async function loadLocations() {
  const body = $('#locations-tbody');
  body.innerHTML = '<tr><td colspan="8" class="tc">Consultando ubicaciones…</td></tr>';
  try {
    const payload = await catalogRequest('/api/v1/catalogos/ubicaciones');
    items = Array.isArray(payload?.data) ? payload.data : [];
    renderCatalogTable({
      tbody: body,
      items,
      columns: [
        { key: 'id_ubicacion', className: 'tr' },
        { key: 'sala' },
        { key: 'rack' },
        { key: 'contenedor' },
        { key: 'charola' },
        { key: 'almacen' },
        { key: 'caja' }
      ],
      actions: [
        { key: 'edit', idKey: 'id_ubicacion', label: 'Editar' },
        { key: 'delete', idKey: 'id_ubicacion', label: 'Eliminar', className: 'btn btn-danger-outline btn-sm' }
      ],
      canEdit: canEdit(),
      emptyMessage: 'Aún no hay ubicaciones registradas. Crea la primera con “Nueva ubicación”.'
    });
    $('#locations-count').textContent = items.length + ' ubicación' + (items.length === 1 ? '' : 'es') + ' registradas';
  } catch (error) {
    body.innerHTML = '';
    const row = document.createElement('tr');
    const cell = document.createElement('td');
    cell.colSpan = 8;
    cell.className = 'tc';
    cell.textContent = error.message + ' ';
    const retry = document.createElement('button');
    retry.className = 'link';
    retry.type = 'button';
    retry.textContent = 'Reintentar';
    retry.addEventListener('click', loadLocations);
    cell.appendChild(retry);
    row.appendChild(cell);
    body.appendChild(row);
    $('#locations-count').textContent = 'No se pudo cargar el catálogo';
  }
}

async function saveLocation(values, item) {
  const normalized = Object.fromEntries(FIELDS.map(field => [field.name, values[field.name] || null]));
  if (FIELDS.every(field => !normalized[field.name])) {
    throw new Error('Captura al menos un dato para identificar la ubicación.');
  }
  const id = item?.id_ubicacion;
  await catalogRequest(id ? '/api/v1/catalogos/ubicaciones/' + encodeURIComponent(id) : '/api/v1/catalogos/ubicaciones', {
    method: id ? 'PUT' : 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(normalized)
  });
  notify(id ? 'Ubicación actualizada.' : 'Ubicación creada.');
  await loadLocations();
  document.dispatchEvent(new CustomEvent('locations:changed'));
}

async function deleteLocation(id) {
  const item = items.find(value => String(value.id_ubicacion) === String(id));
  if (!item || !window.confirm('¿Eliminar esta ubicación? Si está asignada a uno o más objetos, no podrá eliminarse.')) return;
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
  editor = createCatalogForm({
    id: 'location-editor',
    breadcrumb: 'Catálogos / Ubicaciones',
    titleNew: 'Nueva ubicación',
    titleEdit: 'Editar ubicación',
    saveLabel: 'Guardar ubicación',
    fields: FIELDS,
    onSave: saveLocation
  });
  $('#locations-create').addEventListener('click', () => editor.open());
  $('#locations-reload').addEventListener('click', loadLocations);
  $('#locations-tbody').addEventListener('click', event => {
    const button = event.target.closest('[data-catalog-action]');
    if (!button) return;
    const { catalogAction, catalogId } = button.dataset;
    if (catalogAction === 'edit') {
      const item = items.find(value => String(value.id_ubicacion) === catalogId);
      if (item) editor.open(item);
    }
    if (catalogAction === 'delete') deleteLocation(catalogId);
  });
  loadLocations();
}

export function showLocations() {
  if (!initialized) initLocations(activeRole);
  loadLocations();
}
