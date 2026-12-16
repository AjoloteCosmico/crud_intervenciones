import { catalogRequest, renderCatalogTable, notify } from './catalog-components.js';

const $ = (selector) => document.querySelector(selector);
let initialized = false;
let users = [];
let roles = [];

function roleLabel(key) {
  return ({ consulta: 'Consulta', edicion: 'Edición', administrador: 'Administrador' })[key] || key;
}
function renderUsers() {
  const query = ($('#users-search')?.value || '').trim().toLocaleLowerCase();
  const filtered = users.filter(user => [user.nombre, user.email, user.nombre_rol, user.rol].join(' ').toLocaleLowerCase().includes(query));
  renderCatalogTable({
    tbody: $('#users-tbody'),
    items: filtered,
    columns: [
      { key: 'id_usuario', className: 'tr' },
      { key: 'nombre' },
      { key: 'email' },
      { value: user => roleLabel(user.rol) },
      { value: user => user.activo ? 'Activo' : 'Inactivo' },
      { value: user => new Date(user.created_at).toLocaleDateString('es-MX') }
    ],
    actions: [{ key: 'edit', label: 'Administrar', className: 'btn btn-secondary btn-sm', requiresEdit: true, idKey: 'id_usuario' }],
    canEdit: true,
    emptyMessage: 'No hay usuarios que coincidan con la búsqueda.',
    colspan: 7
  });
  $('#users-count').textContent = filtered.length + ' de ' + users.length + ' usuarios';
}
function renderRoles() {
  const root = $('#roles-list');
  root.replaceChildren();
  for (const role of roles) {
    const card = document.createElement('article');
    card.className = 'card';
    card.style.marginBottom = '12px';
    const heading = document.createElement('h3');
    heading.textContent = role.nombre;
    const description = document.createElement('p');
    description.className = 'hint';
    description.textContent = role.descripcion || '';
    const list = document.createElement('ul');
    list.style.margin = '12px 0 0';
    for (const permission of role.permisos || []) {
      const item = document.createElement('li');
      item.textContent = permission;
      list.appendChild(item);
    }
    card.append(heading, description, list);
    root.appendChild(card);
  }
}
async function loadUsers() {
  const payload = await catalogRequest('/api/v1/admin/usuarios');
  users = payload.data || [];
  renderUsers();
}
async function loadRoles() {
  const payload = await catalogRequest('/api/v1/admin/roles');
  roles = payload.data || [];
  renderRoles();
}
function openEditor(user) {
  const dialog = $('#user-edit-dialog');
  $('#user-edit-title').textContent = user.nombre;
  $('#user-edit-email').textContent = user.email;
  $('#user-edit-role').value = user.rol;
  $('#user-edit-active').checked = user.activo;
  $('#user-edit-error').textContent = '';
  dialog.dataset.userId = String(user.id_usuario);
  dialog.showModal();
}
async function saveUser() {
  const id = $('#user-edit-dialog').dataset.userId;
  const role = $('#user-edit-role').value;
  const active = $('#user-edit-active').checked;
  const button = $('#user-edit-save');
  button.disabled = true;
  try {
    await catalogRequest('/api/v1/admin/usuarios/' + encodeURIComponent(id), {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ rol: role, activo: active })
    });
    $('#user-edit-dialog').close();
    await loadUsers();
    notify('Usuario actualizado.');
  } catch (error) {
    $('#user-edit-error').textContent = error.message;
  } finally {
    button.disabled = false;
  }
}
export function initUsers(role) {
  if (role !== 'administrador') return;
  if (!initialized) {
    initialized = true;
    $('#users-search').addEventListener('input', renderUsers);
    $('#users-reload').addEventListener('click', () => Promise.all([loadUsers(), loadRoles()]).catch(error => notify(error.message)));
    $('#users-tbody').addEventListener('click', event => {
      const button = event.target.closest('[data-catalog-action="edit"]');
      if (!button) return;
      const user = users.find(item => String(item.id_usuario) === button.dataset.catalogId);
      if (user) openEditor(user);
    });
    $('#user-edit-cancel').addEventListener('click', () => $('#user-edit-dialog').close());
    $('#user-edit-save').addEventListener('click', saveUser);
  }
  Promise.all([loadUsers(), loadRoles()]).catch(error => notify(error.message));
}
export function showUsers() {
  Promise.all([loadUsers(), loadRoles()]).catch(error => notify(error.message));
}
