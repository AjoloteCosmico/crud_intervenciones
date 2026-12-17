'use strict';
import { initDashboard, setDashboardUser } from './dashboard.js';
import { showCatalog, setCatalogRole } from './catalog.js';
import { initObjectEditor } from './object-editor.js';
import { initTypes, setTypesRole, showTypes } from './types.js';
import { initLocations, setLocationsRole, showLocations } from './locations.js';
import { initAcquisitions, setAcquisitionsRole, showAcquisitions } from './acquisitions.js';
import { initMovements, setMovementsRole, showMovements, selectMovementObject } from './movements.js';
import { initUsers, showUsers } from './users.js';

const $ = (selector) => document.querySelector(selector);
const loginSection = $('#s-login');
const appSection = $('#s-app');
const statusNode = $('#auth-status');
const submitButton = $('#auth-submit');
const themeButton = $('#themeBtn');
const themeIcon = $('#themeIcon');
const themeLabel = $('#themeLabel');
function applyTheme(theme, persist = false) {
  const selected = theme === 'dark' ? 'dark' : 'light';
  document.documentElement.dataset.theme = selected;
  document.documentElement.style.colorScheme = selected;
  if (themeIcon) themeIcon.className = selected === 'dark' ? 'fa-solid fa-sun' : 'fa-solid fa-moon';
  if (themeLabel) themeLabel.textContent = selected === 'dark' ? 'Modo claro' : 'Modo oscuro';
  if (themeButton) themeButton.setAttribute('aria-label', selected === 'dark' ? 'Cambiar a modo claro' : 'Cambiar a modo oscuro');
  if (persist) {
    try { localStorage.setItem('colecciones-theme', selected); } catch (_) {}
  }
}
let initialTheme = 'light';
try { initialTheme = localStorage.getItem('colecciones-theme') || 'light'; } catch (_) {}
applyTheme(initialTheme);
themeButton?.addEventListener('click', () => {
  applyTheme(document.documentElement.dataset.theme === 'dark' ? 'light' : 'dark', true);
});


// Tema visual: una sola fuente de verdad en <html data-theme="...">.
const THEME_KEY = 'crud-intervenciones-theme';
const themeButton = $('#themeBtn');
function applyTheme(theme, persist = false) {
  const normalized = theme === 'dark' ? 'dark' : 'light';
  document.documentElement.dataset.theme = normalized;
  document.documentElement.style.colorScheme = normalized;
  if (themeButton) {
    const dark = normalized === 'dark';
    $('#themeIcon').className = dark ? 'fa-solid fa-sun' : 'fa-solid fa-moon';
    $('#themeLabel').textContent = dark ? 'Modo claro' : 'Modo oscuro';
    themeButton.setAttribute('aria-label', dark ? 'Cambiar a modo claro' : 'Cambiar a modo oscuro');
    themeButton.setAttribute('aria-pressed', String(dark));
    themeButton.title = dark ? 'Cambiar a modo claro' : 'Cambiar a modo oscuro';
  }
  if (persist) {
    try { localStorage.setItem(THEME_KEY, normalized); } catch (_) { /* almacenamiento no disponible */ }
  }
}
function initializeTheme() {
  let saved = null;
  try { saved = localStorage.getItem(THEME_KEY); } catch (_) { /* almacenamiento no disponible */ }
  applyTheme(saved === 'dark' ? 'dark' : 'light');
}
themeButton?.addEventListener('click', () => {
  const next = document.documentElement.dataset.theme === 'dark' ? 'light' : 'dark';
  applyTheme(next, true);
});
initializeTheme();

function csrfToken() {
  const match = document.cookie.split('; ').find(row => row.startsWith('intervenciones_csrf='));
  return match ? decodeURIComponent(match.split('=').slice(1).join('=')) : '';
}
async function requestJSON(url, options = {}) {
  const response = await fetch(url, { credentials: 'same-origin', cache: 'no-store', ...options });
  if (response.status === 204) return { ok: true, data: null };
  let payload = {};
  try { payload = await response.json(); } catch (_) {}
  if (!response.ok) {
    const error = new Error(payload?.error?.message || 'No fue posible completar la solicitud');
    error.status = response.status;
    throw error;
  }
  return payload;
}
function showLogin(message = '') {
  appSection.style.display = 'none';
  loginSection.style.display = 'flex';
  statusNode.textContent = message;
  $('#lg-pass').value = '';
  $('#registerForm').hidden = true;
  $('#loginForm').hidden = false;
  $('#login-tab').setAttribute('aria-selected', 'true');
  $('#register-tab').setAttribute('aria-selected', 'false');
  $('#login-tab').className = 'btn btn-primary';
  $('#register-tab').className = 'btn btn-secondary';
  document.querySelectorAll('.admin-only').forEach(node => { node.hidden = true; });
  setDashboardUser(null);
}
function navigate(view) {
  const dashboard = $('#v-dashboard');
  const catalog = $('#v-catalog');
  const types = $('#v-types');
  const locations = $('#v-locations');
  const acquisitions = $('#v-acquisitions');
  const movements = $('#v-movements');
  const users = $('#v-users');
  if (!dashboard || !catalog || !types || !locations || !acquisitions || !movements || !users) return;

  dashboard.classList.toggle('hidden', view !== 'dashboard');
  catalog.classList.toggle('hidden', view !== 'catalog');
  types.classList.toggle('hidden', view !== 'types');
  locations.classList.toggle('hidden', view !== 'locations');
  acquisitions.classList.toggle('hidden', view !== 'acquisitions');
  movements.classList.toggle('hidden', view !== 'movements');
  users.classList.toggle('hidden', view !== 'users');
  document.querySelectorAll('[data-view]').forEach(button => {
    if (button.classList.contains('nav-item')) {
      if (button.dataset.view === view) button.setAttribute('aria-current', 'page');
      else button.removeAttribute('aria-current');
    }
  });
  window.scrollTo({ top: 0, behavior: 'auto' });
  if (view === 'catalog') showCatalog();
  if (view === 'types') showTypes();
  if (view === 'locations') showLocations();
  if (view === 'acquisitions') showAcquisitions();
  if (view === 'movements') showMovements();
  if (view === 'users') showUsers();
}

document.addEventListener('click', event => {
  const button = event.target.closest('[data-view]');
  if (!button || !appSection.contains(button)) return;
  navigate(button.dataset.view);
});

document.addEventListener('objects:changed', () => showCatalog());
document.addEventListener('movement:navigate', async event => {
  navigate('movements');
  const id = event.detail?.objectId;
  if (id) await selectMovementObject(id);
});
document.addEventListener('auth:expired', () => {
  showLogin('Tu sesión expiró. Inicia sesión nuevamente.');
});

function showApp(user) {
  loginSection.style.display = 'none';
  appSection.style.display = 'flex';
  $('#current-user').textContent = user.nombre + ' · ' + user.email;
  $('#current-role').textContent = user.nombre_rol;
  setDashboardUser(user);
  setCatalogRole(user.rol);
  setTypesRole(user.rol);
  setLocationsRole(user.rol);
  setAcquisitionsRole(user.rol);
  setMovementsRole(user.rol);
  document.querySelectorAll('.admin-only').forEach(node => { node.hidden = user.rol !== 'administrador'; });
  document.querySelectorAll('[data-object-create]').forEach(button => { button.hidden = user.rol !== 'edicion' && user.rol !== 'administrador'; });
  initObjectEditor(user.rol);
  initTypes(user.rol);
  initLocations(user.rol);
  initAcquisitions(user.rol);
  initMovements(user.rol);
  initUsers(user.rol);
  initDashboard(logout);
  navigate('dashboard');
}
async function checkSession() {
  try {
    const payload = await requestJSON('/api/v1/auth/me');
    showApp(payload.data);
  } catch (error) {
    showLogin(error.status === 401 ? 'Inicia sesión para continuar.' : 'No fue posible validar la sesión. Recarga la página para intentar de nuevo.');
  }
}

function setAuthTab(tab) {
  const registering = tab === 'register';
  $('#loginForm').hidden = registering;
  $('#registerForm').hidden = !registering;
  $('#login-tab').className = registering ? 'btn btn-secondary' : 'btn btn-primary';
  $('#register-tab').className = registering ? 'btn btn-primary' : 'btn btn-secondary';
  $('#login-tab').setAttribute('aria-selected', String(!registering));
  $('#register-tab').setAttribute('aria-selected', String(registering));
  statusNode.textContent = '';
}
$('#login-tab').addEventListener('click', () => setAuthTab('login'));
$('#register-tab').addEventListener('click', () => setAuthTab('register'));
$('#registerForm').addEventListener('submit', async event => {
  event.preventDefault();
  statusNode.textContent = '';
  const button = $('#register-submit');
  const nombre = $('#reg-name').value.trim();
  const email = $('#reg-email').value.trim();
  const password = $('#reg-pass').value;
  if (!nombre || !email || password.length < 12) {
    statusNode.textContent = 'Completa los datos y utiliza una contraseña de al menos 12 caracteres.';
    return;
  }
  button.disabled = true;
  button.textContent = 'Creando cuenta…';
  try {
    await requestJSON('/api/v1/auth/register', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'Accept': 'application/json' },
      body: JSON.stringify({ nombre, email, password })
    });
    $('#lg-email').value = email;
    $('#reg-pass').value = '';
    $('#registerForm').reset();
    setAuthTab('login');
    statusNode.textContent = 'Cuenta creada con permisos de consulta. Ya puedes entrar.';
  } catch (error) {
    statusNode.textContent = error.message;
  } finally {
    button.disabled = false;
    button.textContent = 'Crear cuenta';
  }
});

$('#loginForm').addEventListener('submit', async (event) => {
  event.preventDefault();
  statusNode.textContent = '';
  const email = $('#lg-email').value.trim();
  const password = $('#lg-pass').value;
  if (!email || !password) { statusNode.textContent = 'Escribe tu correo y contraseña.'; return; }
  submitButton.disabled = true;
  submitButton.textContent = 'Verificando…';
  try {
    const payload = await requestJSON('/api/v1/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'Accept': 'application/json' },
      body: JSON.stringify({ email, password })
    });
    showApp(payload.data);
    $('#lg-pass').value = '';
  } catch (error) {
    statusNode.textContent = error.status === 429 ? 'Demasiados intentos. Espera antes de volver a intentar.' : error.message;
  } finally {
    submitButton.disabled = false;
    submitButton.textContent = 'Entrar';
  }
});
async function logout() {
  try {
    await requestJSON('/api/v1/auth/logout', {
      method: 'POST',
      headers: { 'X-CSRF-Token': csrfToken(), 'Accept': 'application/json' }
    });
  } catch (error) {
    if (error.status !== 401) {
      statusNode.textContent = 'No fue posible cerrar la sesión en el servidor. Intenta de nuevo.';
      return;
    }
  }
  showLogin('Has cerrado sesión.');
}
$('#logoutBtn').addEventListener('click', logout);
$('#eye').addEventListener('click', () => {
  const input = $('#lg-pass');
  const visible = input.type === 'password';
  input.type = visible ? 'text' : 'password';
  $('#eye').setAttribute('aria-pressed', String(visible));
  $('#eye').setAttribute('aria-label', visible ? 'Ocultar contraseña' : 'Mostrar contraseña');
  $('#eye i').className = visible ? 'fa-solid fa-eye-slash' : 'fa-solid fa-eye';
});
checkSession();
