'use strict';
import { catalogRequest, createCatalogForm, notify, renderCatalogTable } from './catalog-components.js';

const $ = (selector, root = document) => root.querySelector(selector);
let initialized = false;
let activeRole = 'consulta';
let objects = [];
let locations = [];
let selectedObject = null;
let searchSequence = 0;
let currentPage = 0;
let totalObjects = 0;
const PAGE_SIZE = 25;

const canEdit = () => activeRole === 'edicion' || activeRole === 'administrador';
const todayLocal = () => {
  const now = new Date();
  const local = new Date(now.getTime() - now.getTimezoneOffset() * 60000);
  return local.toISOString().slice(0, 10);
};

const movementForm = createCatalogForm({
  id: 'movement-editor',
  breadcrumb: 'Colecciones / Trayectorias',
  titleNew: 'Registrar movimiento',
  titleEdit: 'Registrar movimiento',
  saveLabel: 'Registrar movimiento',
  fields: [
    { name: 'fecha_movimiento', label: 'Fecha del movimiento', type: 'date', required: true, defaultValue: todayLocal() },
    { name: 'ubicacion_destino_id', label: 'Ubicación destino', type: 'select', required: true, placeholder: 'Seleccionar ubicación…' },
    { name: 'responsable', label: 'Responsable', required: true, maxLength: 180, placeholder: 'Nombre de quien entrega o recibe' },
    { name: 'motivo', label: 'Motivo', required: true, maxLength: 500, placeholder: 'Traslado, préstamo, devolución, resguardo…' },
    { name: 'observaciones', label: 'Observaciones', type: 'textarea', maxLength: 10000, rows: 3 }
  ],
  async onSave(values) {
    if (!selectedObject) throw new Error('Selecciona primero un objeto.');
    await catalogRequest('/api/v1/objetos/' + encodeURIComponent(selectedObject.id_objeto) + '/trayectorias', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        fecha_movimiento: values.fecha_movimiento,
        ubicacion_destino_id: Number(values.ubicacion_destino_id),
        responsable: values.responsable,
        motivo: values.motivo,
        observaciones: values.observaciones
      })
    });
    notify('Movimiento registrado y ubicación actualizada.');
    await loadObjects($('#movements-search').value.trim());
    selectedObject = objects.find(item => String(item.id_objeto) === String(selectedObject.id_objeto)) || selectedObject;
    await loadHistory();
    document.dispatchEvent(new CustomEvent('objects:changed'));
  }
});

function locationName(item) {
  return item.nombre || [item.sala, item.rack, item.contenedor, item.charola, item.almacen, item.caja]
    .filter(Boolean).join(' · ') || 'Ubicación ' + item.id_ubicacion;
}

async function loadLocations() {
  const payload = await catalogRequest('/api/v1/catalogos/ubicaciones');
  locations = Array.isArray(payload?.data) ? payload.data : [];
  movementForm.setOptions('ubicacion_destino_id', locations.map(item => ({
    value: item.id_ubicacion, label: locationName(item)
  })), 'Seleccionar ubicación destino…');
}

function renderObjects() {
  renderCatalogTable({
    tbody: $('#movements-objects-tbody'),
    items: objects,
    columns: [
      { key: 'id_objeto', className: 'tr' },
      { value: item => item.nombre || 'Sin nombre', className: 'tl' },
      { key: 'tipo', className: 'tl' },
      { value: item => item.ubicacion || 'Sin ubicación', className: 'tl' }
    ],
    actions: [
      { key: 'history', label: 'Ver trayectoria', className: 'btn btn-secondary btn-sm', idKey: 'id_objeto' },
      { key: 'move', label: 'Mover', className: 'btn btn-primary btn-sm', idKey: 'id_objeto', requiresEdit: true }
    ],
    canEdit: canEdit(),
    colspan: 5,
    emptyMessage: 'No hay objetos que coincidan con la búsqueda.'
  });
  const from = totalObjects === 0 ? 0 : currentPage * PAGE_SIZE + 1;
  const to = Math.min((currentPage + 1) * PAGE_SIZE, totalObjects);
  $('#movements-objects-count').textContent = 'Mostrando ' + from + '–' + to + ' de ' + totalObjects + ' objetos';
  $('#movements-prev').disabled = currentPage === 0;
  $('#movements-next').disabled = (currentPage + 1) * PAGE_SIZE >= totalObjects;
}

async function loadObjects(query = '') {
  const sequence = ++searchSequence;
  const body = $('#movements-objects-tbody');
  body.innerHTML = '<tr><td colspan="5" class="tc">Consultando objetos…</td></tr>';
  try {
    const params = new URLSearchParams({ limit: String(PAGE_SIZE), offset: String(currentPage * PAGE_SIZE) });
    if (query) params.set('q', query);
    const payload = await catalogRequest('/api/v1/objetos?' + params.toString());
    if (sequence !== searchSequence) return;
    objects = Array.isArray(payload?.data) ? payload.data : [];
    totalObjects = Number(payload.pagination?.total ?? objects.length);
    renderObjects();
  } catch (error) {
    if (sequence !== searchSequence) return;
    objects = [];
    totalObjects = 0;
    body.replaceChildren();
    const row = document.createElement('tr');
    const cell = document.createElement('td');
    cell.colSpan = 5;
    cell.className = 'tc';
    cell.textContent = error.message;
    row.appendChild(cell);
    body.appendChild(row);
    $('#movements-objects-count').textContent = 'No se pudo consultar el inventario';
    $('#movements-prev').disabled = true;
    $('#movements-next').disabled = true;
  }
}

function renderHistory(items) {
  renderCatalogTable({
    tbody: $('#movements-history-tbody'),
    items,
    columns: [
      { key: 'fecha_movimiento', className: 'tl' },
      { value: item => item.ubicacion_origen || 'Sin ubicación previa', className: 'tl' },
      { value: item => item.ubicacion_destino || '—', className: 'tl' },
      { value: item => item.responsable || '—', className: 'tl' },
      { value: item => item.motivo || '—', className: 'tl' },
      { value: item => item.observaciones || '—', className: 'tl' }
    ],
    colspan: 6,
    emptyMessage: 'Este objeto todavía no tiene movimientos registrados.'
  });
  $('#movements-history-count').textContent = items.length + ' movimiento' + (items.length === 1 ? '' : 's') + ' en el historial';
}

async function loadHistory() {
  if (!selectedObject) return;
  $('#movements-selected-title').textContent = (selectedObject.nombre || 'Objeto sin nombre') + ' · #' + selectedObject.id_objeto;
  $('#movements-selected-location').textContent = 'Ubicación actual: ' + (selectedObject.ubicacion || 'Sin asignar');
  $('#movements-history-tbody').innerHTML = '<tr><td colspan="6" class="tc">Consultando historial…</td></tr>';
  try {
    const payload = await catalogRequest('/api/v1/objetos/' + encodeURIComponent(selectedObject.id_objeto) + '/trayectorias');
    renderHistory(Array.isArray(payload?.data) ? payload.data : []);
  } catch (error) {
    $('#movements-history-tbody').replaceChildren();
    const row = document.createElement('tr');
    const cell = document.createElement('td');
    cell.colSpan = 6;
    cell.className = 'tc';
    cell.textContent = error.message;
    row.appendChild(cell);
    $('#movements-history-tbody').appendChild(row);
    $('#movements-history-count').textContent = 'No se pudo cargar el historial';
  }
}

async function selectObject(id, openForm = false) {
  const object = objects.find(item => String(item.id_objeto) === String(id));
  if (!object) {
    $('#movements-search').value = String(id);
    currentPage = 0;
    await loadObjects(String(id));
  }
  selectedObject = objects.find(item => String(item.id_objeto) === String(id)) || null;
  if (!selectedObject) return;
  $('#movements-history-panel').hidden = false;
  await loadHistory();
  if (openForm && canEdit()) {
    await loadLocations();
    movementForm.setOptions('ubicacion_destino_id', locations.map(item => ({
      value: item.id_ubicacion, label: locationName(item)
    })), 'Seleccionar ubicación destino…');
    movementForm.open();
  }
}

export function setMovementsRole(role = 'consulta') {
  activeRole = role;
  const button = $('#movements-create');
  if (button) button.hidden = !canEdit();
}

export function initMovements(role = activeRole) {
  setMovementsRole(role);
  if (initialized) return;
  initialized = true;
  $('#movements-reload').addEventListener('click', () => loadObjects($('#movements-search').value.trim()));
  $('#movements-create').addEventListener('click', async () => {
    if (!canEdit()) return;
    if (!selectedObject) {
      notify('Selecciona un objeto para registrar su movimiento.');
      return;
    }
    try {
      await loadLocations();
      movementForm.open();
    } catch (error) {
      notify(error.message);
    }
  });
  $('#movements-search').addEventListener('input', () => {
    currentPage = 0;
    loadObjects($('#movements-search').value.trim());
  });
  $('#movements-prev').addEventListener('click', () => {
    if (currentPage > 0) {
      currentPage -= 1;
      loadObjects($('#movements-search').value.trim());
    }
  });
  $('#movements-next').addEventListener('click', () => {
    if ((currentPage + 1) * PAGE_SIZE < totalObjects) {
      currentPage += 1;
      loadObjects($('#movements-search').value.trim());
    }
  });
  document.addEventListener('movement:open', async event => {
    const id = event.detail?.objectId;
    if (id) await selectMovementObject(id);
  });
  $('#movements-objects-tbody').addEventListener('click', async event => {
    const button = event.target.closest('[data-catalog-action]');
    if (!button) return;
    const id = button.dataset.catalogId;
    await selectObject(id, button.dataset.catalogAction === 'move');
  });
  $('#movements-history-reload').addEventListener('click', loadHistory);
  loadLocations().catch(error => notify(error.message));
  loadObjects();
}

export function showMovements() {
  if (!initialized) initMovements(activeRole);
  else loadObjects($('#movements-search').value.trim());
}

export async function openMovementHistory(id) {
  document.dispatchEvent(new CustomEvent('movement:open', { detail: { objectId: String(id) } }));
}

export async function selectMovementObject(id) {
  if (!initialized) initMovements(activeRole);
  await selectObject(id, false);
}
