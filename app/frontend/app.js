'use strict';
import { initDashboard, setDashboardUser } from './dashboard.js';
import { showCatalog } from './catalog.js';
const $ = (selector) => document.querySelector(selector);
const loginSection = $('#s-login');
const appSection = $('#s-app');
const statusNode = $('#auth-status');
const submitButton = $('#auth-submit');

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
  setDashboardUser(null);
}
function navigate(view) {
  const dashboard = $('#v-dashboard');
  const catalog = $('#v-catalog');
  if (!dashboard || !catalog) return;

  dashboard.classList.toggle('hidden', view !== 'dashboard');
  catalog.classList.toggle('hidden', view !== 'catalog');
  document.querySelectorAll('[data-view]').forEach(button => {
    if (button.classList.contains('nav-item')) {
      if (button.dataset.view === view) button.setAttribute('aria-current', 'page');
      else button.removeAttribute('aria-current');
    }
  });
  window.scrollTo({ top: 0, behavior: 'auto' });
  if (view === 'catalog') showCatalog();
}

document.addEventListener('click', event => {
  const button = event.target.closest('[data-view]');
  if (!button || !appSection.contains(button)) return;
  navigate(button.dataset.view);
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
