'use strict';

const $ = (selector, root = document) => root.querySelector(selector);
const PAGE_SIZE = 25;

let initialized = false;
let currentPage = 0;
let totalItems = 0;
let searchTimer = null;
let requestSequence = 0;
let currentItems = [];
let currentRole = 'consulta';

export function setCatalogRole(role) {
  currentRole = role || 'consulta';
  const button = $('#catalog-create');
  if (button) button.hidden = currentRole !== 'edicion' && currentRole !== 'administrador';
}

function escapeHTML(value) {
  return String(value ?? '').replace(/[&<>"']/g, (character) => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
  })[character]);
}

function displayDimension(value) {
  if (value === null || value === undefined || value === '') return '—';
  const number = Number(value);
  return Number.isFinite(number)
    ? number.toLocaleString('es-MX', { maximumFractionDigits: 2 })
    : '—';
}

async function apiGet(path) {
  const response = await fetch(path, {
    method: 'GET',
    credentials: 'same-origin',
    cache: 'no-store',
    headers: { Accept: 'application/json' }
  });

  let payload = null;
  try { payload = await response.json(); } catch (_) {}

  if (!response.ok) {
    const message = payload?.error?.message
      || (response.status === 401
        ? 'La sesión expiró. Cierra sesión e ingresa nuevamente.'
        : 'No fue posible consultar el catálogo.');
    const error = new Error(message);
    error.status = response.status;
    throw error;
  }
  return payload;
}

function buildParams() {
  const params = new URLSearchParams();
  const query = $('#catalog-search').value.trim();
  const typeID = $('#catalog-type').value;
  const quality = $('#catalog-quality').value;

  if (query) params.set('q', query);
  if (typeID) params.set('tipo_id', typeID);
  if (quality) params.set('calidad_imagen', quality);

  params.set('limit', String(PAGE_SIZE));
  params.set('offset', String(currentPage * PAGE_SIZE));
  return params;
}

function renderRows(items) {
  const tbody = $('#catalog-tbody');
  if (!items.length) {
    tbody.innerHTML = '<tr><td colspan="11" class="tc" style="height:90px;color:var(--muted)">No hay objetos que coincidan con la consulta.</td></tr>';
    return;
  }

  tbody.innerHTML = items.map((item) => {
    const quality = item.calidad_imagen || '';
    const qualityClass = quality === 'Baja' ? 'low' : quality === 'Media' ? 'warn' : 'ok';
    const qualityAlert = quality === 'Baja' ? 'alert-low' : quality === 'Media' ? 'alert-mid' : '';
    const missingLocation = !item.ubicacion;

    return `<tr>
      <td class="tr">${escapeHTML(item.id_objeto)}</td>
      <td class="tl"><b style="font-weight:500">${escapeHTML(item.nombre || 'Sin nombre')}</b></td>
      <td class="tl">${escapeHTML(item.tipo || '—')}</td>
      <td class="tl">${escapeHTML(item.autor || '—')}</td>
      <td class="tl">${escapeHTML(item.epoca || '—')}</td>
      <td class="tl ${missingLocation ? 'alert-mid' : ''}">${missingLocation ? 'Sin asignar' : escapeHTML(item.ubicacion)}</td>
      <td class="tr">${displayDimension(item.largo_alto)}</td>
      <td class="tr">${displayDimension(item.ancho)}</td>
      <td class="tc ${qualityAlert}">${quality ? `<span class="pill ${qualityClass}">${escapeHTML(quality)}</span>` : '—'}</td>
      <td class="tc">${escapeHTML(item.ultimo_movimiento || '—')}</td>
      <td class="tc"><div class="catalog-actions"><button class="icon-btn" type="button" data-object-history="${escapeHTML(item.id_objeto)}" aria-label="Ver trayectoria del objeto ${escapeHTML(item.id_objeto)}" title="Ver trayectoria"><i class="fa-solid fa-clock-rotate-left" aria-hidden="true"></i></button>${currentRole === 'edicion' || currentRole === 'administrador' ? `<button class="icon-btn" type="button" data-object-edit="${escapeHTML(item.id_objeto)}" aria-label="Editar objeto ${escapeHTML(item.id_objeto)}"><i class="fa-solid fa-pen" aria-hidden="true"></i></button><button class="icon-btn" type="button" data-object-delete="${escapeHTML(item.id_objeto)}" aria-label="Dar de baja objeto ${escapeHTML(item.id_objeto)}"><i class="fa-solid fa-trash" aria-hidden="true"></i></button>` : ''}</div></td>
    </tr>`;
  }).join('');
}

function updatePagination() {
  const from = totalItems === 0 ? 0 : currentPage * PAGE_SIZE + 1;
  const to = Math.min((currentPage + 1) * PAGE_SIZE, totalItems);

  $('#catalog-count').textContent = `Mostrando ${from}–${to} de ${totalItems} objetos`;
  $('#catalog-prev').disabled = currentPage === 0;
  $('#catalog-next').disabled = (currentPage + 1) * PAGE_SIZE >= totalItems;
}

function setLoading() {
  $('#catalog-tbody').innerHTML = '<tr><td colspan="11" class="tc" style="height:90px;color:var(--muted)"><i class="fa-solid fa-circle-notch fa-spin" aria-hidden="true"></i> Consultando objetos…</td></tr>';
  $('#catalog-count').textContent = 'Consultando catálogo…';
  $('#catalog-prev').disabled = true;
  $('#catalog-next').disabled = true;
}

async function loadObjects() {
  const sequence = ++requestSequence;
  setLoading();

  try {
    const params = buildParams();
    const payload = await apiGet('/api/v1/objetos?' + params.toString());
    if (sequence !== requestSequence) return;

    currentItems = Array.isArray(payload.data) ? payload.data : [];
    totalItems = Number(payload.pagination?.total ?? currentItems.length);
    renderRows(currentItems);
    updatePagination();
  } catch (error) {
    if (sequence !== requestSequence) return;

    currentItems = [];
    totalItems = 0;
    $('#catalog-tbody').innerHTML = `<tr><td colspan="11" class="tc" style="height:90px;color:var(--danger)">${escapeHTML(error.message)} <button class="link" type="button" id="catalog-retry">Reintentar</button></td></tr>`;
    $('#catalog-count').textContent = 'No se pudo cargar el catálogo';
    $('#catalog-prev').disabled = true;
    $('#catalog-next').disabled = true;
    $('#catalog-retry')?.addEventListener('click', loadObjects);
  }
}

async function loadTypes() {
  const select = $('#catalog-type');
  try {
    const payload = await apiGet('/api/v1/catalogos/tipos');
    const types = Array.isArray(payload.data) ? payload.data : [];
    select.innerHTML = '<option value="">Todos los tipos</option>' + types.map((type) =>
      `<option value="${escapeHTML(type.id_tipo)}">${escapeHTML(type.nombre)}</option>`
    ).join('');
  } catch (error) {
    // El listado sigue siendo utilizable aunque falle la carga del filtro.
    select.innerHTML = '<option value="">Todos los tipos (filtro no disponible)</option>';
  }
}

function resetAndLoad() {
  currentPage = 0;
  loadObjects();
}

export function initCatalog() {
  if (initialized) return;
  initialized = true;

  document.addEventListener('types:changed', loadTypes);

  $('#catalog-tbody').addEventListener('click', async event => {
    const history = event.target.closest('[data-object-history]');
    const edit = event.target.closest('[data-object-edit]');
    const remove = event.target.closest('[data-object-delete]');
    if (history) {
      document.dispatchEvent(new CustomEvent('movement:navigate', { detail: { objectId: history.dataset.objectHistory } }));
      return;
    }
    if (edit) {
      const module = await import('./object-editor.js');
      module.editObject(edit.dataset.objectEdit);
      return;
    }
    if (remove) {
      const module = await import('./object-editor.js');
      await module.removeObject(remove.dataset.objectDelete);
    }
  });
  $('#catalog-create').addEventListener('click', async () => {
    const module = await import('./object-editor.js');
    module.createObject();
  });
  $('#catalog-search').addEventListener('input', () => {
    window.clearTimeout(searchTimer);
    searchTimer = window.setTimeout(resetAndLoad, 300);
  });
  $('#catalog-type').addEventListener('change', resetAndLoad);
  $('#catalog-quality').addEventListener('change', resetAndLoad);
  $('#catalog-reload').addEventListener('click', loadObjects);
  $('#catalog-prev').addEventListener('click', () => {
    if (currentPage > 0) {
      currentPage -= 1;
      loadObjects();
    }
  });
  $('#catalog-next').addEventListener('click', () => {
    if ((currentPage + 1) * PAGE_SIZE < totalItems) {
      currentPage += 1;
      loadObjects();
    }
  });

  loadTypes();
}

export function showCatalog() {
  if (!initialized) initCatalog();
  loadObjects();
}
