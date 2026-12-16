'use strict';
import { initDashboard, setDashboardUser } from './dashboard.js';
const $ = (selector) => document.querySelector(selector);
const loginSection = $('#s-login');
const appSection = $('#s-app');
const statusNode = $('#auth-status');
const submitButton = $('#auth-submit');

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
function showApp(user) {
  loginSection.style.display = 'none';
  appSection.style.display = 'flex';
  $('#current-user').textContent = user.nombre + ' · ' + user.email;
  $('#current-role').textContent = user.nombre_rol;
  setDashboardUser(user);
  initDashboard(logout);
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
