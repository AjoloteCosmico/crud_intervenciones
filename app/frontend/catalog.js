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

    return `<tr data-id="${escapeHTML(item.id_objeto)}">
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
      <td class="tc"><button class="icon-btn kebab" type="button" aria-label="Acciones de ${escapeHTML(item.nombre || 'objeto')}" aria-haspopup="menu"><i class="fa-solid fa-ellipsis-vertical" aria-hidden="true"></i></button></td>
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

function canEdit() { return currentRole === 'edicion' || currentRole === 'administrador'; }
function findItem(id) { return currentItems.find((item) => String(item.id_objeto) === String(id)); }
let menuObjectId = null;
let drawerObjectId = null;
let drawerOpener = null;

function closeKebab() { $('#kebabMenu').classList.add('hidden'); }
function openKebab(button, id) {
  const menu = $('#kebabMenu');
  const box = button.getBoundingClientRect();
  menuObjectId = id;
  menu.innerHTML = [
    '<button type="button" role="menuitem" data-k="ver"><i class="fa-solid fa-id-card" aria-hidden="true"></i> Ver ficha técnica</button>',
    '<button type="button" role="menuitem" data-k="trayectoria"><i class="fa-solid fa-clock-rotate-left" aria-hidden="true"></i> Ver trayectoria</button>',
    canEdit() ? '<hr><button type="button" role="menuitem" data-k="editar"><i class="fa-solid fa-pen" aria-hidden="true"></i> Editar</button>' : '',
    canEdit() ? '<button type="button" role="menuitem" class="danger" data-k="baja"><i class="fa-solid fa-trash" aria-hidden="true"></i> Dar de baja</button>' : ''
  ].join('');
  menu.classList.remove('hidden');
  menu.style.top = Math.min(box.bottom + 4, innerHeight - menu.offsetHeight - 8) + 'px';
  menu.style.left = Math.max(8, box.right - menu.offsetWidth) + 'px';
  menu.querySelector('button')?.focus();
}

function detailRow(label, value) { return `<dt>${label}</dt><dd>${value}</dd>`; }
function openDrawer(id, opener = document.activeElement) {
  const item = findItem(id);
  if (!item) return;
  drawerObjectId = id;
  drawerOpener = opener;
  const quality = item.calidad_imagen;
  const qualityClass = quality === 'Baja' ? 'low' : quality === 'Media' ? 'warn' : 'ok';
  $('#dwTitle').textContent = item.nombre || 'Ficha técnica del objeto';
  $('#dwBody').innerHTML = `<div style="margin:0 0 18px;text-align:center"><img id="dwImage" alt="Fotografía de ${escapeHTML(item.nombre || 'objeto')}" style="display:none;max-width:100%;max-height:300px;object-fit:contain;border-radius:8px"></div><dl class="kv">
    ${detailRow('ID objeto', escapeHTML(item.id_objeto))}
    ${detailRow('Tipo', escapeHTML(item.tipo || '—'))}
    ${detailRow('Autor', escapeHTML(item.autor || '—'))}
    ${detailRow('Época', escapeHTML(item.epoca || '—'))}
    ${detailRow('Ubicación actual', item.ubicacion ? escapeHTML(item.ubicacion) : '<span class="pill warn">Sin asignar</span>')}
    ${detailRow('Alto / largo', displayDimension(item.largo_alto) + (item.largo_alto != null ? ' cm' : ''))}
    ${detailRow('Ancho', displayDimension(item.ancho) + (item.ancho != null ? ' cm' : ''))}
    ${detailRow('Calidad de imagen', quality ? `<span class="pill ${qualityClass}">${escapeHTML(quality)}</span>` : '—')}
    ${detailRow('Último movimiento', escapeHTML(item.ultimo_movimiento || '—'))}
  </dl>`;
  const photo = $('#dwImage');
  photo.onload = () => { photo.style.display = 'inline-block'; };
  photo.onerror = () => { photo.style.display = 'none'; photo.removeAttribute('src'); };
  photo.src = '/api/v1/objetos/' + encodeURIComponent(id) + '/imagen?v=' + Date.now();
  $('#dwEdit').hidden = !canEdit();
  $('#drawer').classList.add('open');
  $('#drawer').setAttribute('aria-hidden', 'false');
  $('#scrim').classList.add('on');
  $('#dwClose').focus();
}
function closeDrawer() {
  $('#drawer').classList.remove('open');
  $('#drawer').setAttribute('aria-hidden', 'true');
  $('#scrim').classList.remove('on');
  drawerObjectId = null;
  drawerOpener?.focus?.();
}
function goToHistory(id) {
  document.dispatchEvent(new CustomEvent('movement:navigate', { detail: { objectId: String(id) } }));
}
async function editFromCatalog(id) {
  const module = await import('./object-editor.js');
  module.editObject(id);
}
async function removeFromCatalog(id) {
  const module = await import('./object-editor.js');
  await module.removeObject(id);
}

function initRowActions() {
  $('#catalog-tbody').addEventListener('click', (event) => {
    const row = event.target.closest('tr[data-id]');
    if (!row) return;
    const kebab = event.target.closest('.kebab');
    if (kebab) { openKebab(kebab, row.dataset.id); event.stopPropagation(); return; }
    if (event.target.closest('button, a')) return;
    openDrawer(row.dataset.id, row);
  });
  $('#kebabMenu').addEventListener('click', async (event) => {
    const action = event.target.closest('[data-k]')?.dataset.k;
    if (!action) return;
    const id = menuObjectId;
    closeKebab();
    if (action === 'ver') openDrawer(id);
    if (action === 'trayectoria') goToHistory(id);
    if (action === 'editar') await editFromCatalog(id);
    if (action === 'baja') await removeFromCatalog(id);
  });
  document.addEventListener('click', (event) => { if (!event.target.closest('#kebabMenu')) closeKebab(); });
  document.addEventListener('keydown', (event) => {
    if (event.key !== 'Escape') return;
    closeKebab();
    if ($('#drawer').classList.contains('open')) closeDrawer();
  });
  $('#dwClose').addEventListener('click', closeDrawer);
  $('#scrim').addEventListener('click', closeDrawer);
  $('#dwHist').addEventListener('click', () => { const id = drawerObjectId; closeDrawer(); goToHistory(id); });
  $('#dwEdit').addEventListener('click', async () => { const id = drawerObjectId; closeDrawer(); await editFromCatalog(id); });
}

export function initCatalog() {
  if (initialized) return;
  initialized = true;

  document.addEventListener('types:changed', loadTypes);

  initRowActions();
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
