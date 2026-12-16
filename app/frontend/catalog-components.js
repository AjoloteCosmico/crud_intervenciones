const $ = (selector, root = document) => root.querySelector(selector);

export function escapeHTML(value) {
  return String(value ?? '').replace(/[&<>"']/g, character => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
  })[character]);
}

export function notify(message) {
  const toast = $('#toast');
  if (!toast) return;
  toast.textContent = message;
  toast.classList.add('on');
  window.setTimeout(() => toast.classList.remove('on'), 2800);
}

export async function catalogRequest(path, options = {}) {
  const headers = { Accept: 'application/json', ...(options.headers || {}) };
  if (options.method && options.method !== 'GET') {
    const row = document.cookie.split('; ').find(value => value.startsWith('intervenciones_csrf='));
    headers['X-CSRF-Token'] = row ? decodeURIComponent(row.split('=').slice(1).join('=')) : '';
  }
  const response = await fetch(path, {
    credentials: 'same-origin', cache: 'no-store', ...options, headers
  });
  if (response.status === 204) return null;
  let payload = null;
  try { payload = await response.json(); } catch (_) {}
  if (!response.ok) {
    if (response.status === 401) document.dispatchEvent(new CustomEvent('auth:expired'));
    throw new Error(payload?.error?.message || 'No fue posible completar la operación.');
  }
  return payload;
}

/**
 * Renderiza una tabla de catálogo con columnas y acciones configurables.
 * Las celdas se escriben mediante textContent para evitar interpretar datos como HTML.
 */
export function renderCatalogTable({
  tbody, items, columns, actions = [], canEdit = false,
  emptyMessage = 'No hay registros.', colspan
}) {
  const totalColumns = columns.length + (actions.length ? 1 : 0);
  tbody.replaceChildren();
  if (!items.length) {
    const row = document.createElement('tr');
    const cell = document.createElement('td');
    cell.colSpan = colspan || totalColumns;
    cell.className = 'tc';
    cell.style.cssText = 'height:80px;color:var(--muted)';
    cell.textContent = emptyMessage;
    row.appendChild(cell);
    tbody.appendChild(row);
    return;
  }

  for (const item of items) {
    const row = document.createElement('tr');
    for (const column of columns) {
      const cell = document.createElement('td');
      cell.className = column.className || 'tl';
      const value = typeof column.value === 'function' ? column.value(item) : item[column.key];
      cell.textContent = value == null || value === '' ? '—' : String(value);
      row.appendChild(cell);
    }
    if (actions.length) {
      const cell = document.createElement('td');
      cell.className = 'tc';
      const wrapper = document.createElement('div');
      wrapper.className = 'catalog-actions';
      for (const action of actions) {
        if (action.requiresEdit && !canEdit) continue;
        const button = document.createElement('button');
        button.type = 'button';
        button.className = action.className || 'btn btn-secondary btn-sm';
        button.dataset.catalogAction = action.key;
        button.dataset.catalogId = String(item[action.idKey || 'id']);
        button.textContent = action.label;
        wrapper.appendChild(button);
      }
      if (wrapper.childElementCount) cell.appendChild(wrapper);
      else cell.textContent = '—';
      row.appendChild(cell);
    }
    tbody.appendChild(row);
  }
}

/**
 * Crea un formulario modal configurable. Retorna open(item), close() y setError().
 * onSave recibe (valores, registroOriginal) y puede lanzar un error para mostrarlo.
 */
export function createCatalogForm({
  id, breadcrumb, titleNew, titleEdit, saveLabel, fields, onSave
}) {
  let currentItem = null;
  const dialog = document.createElement('dialog');
  dialog.id = id;
  dialog.style.cssText = 'width:min(560px,94vw);max-height:90vh;overflow:auto;padding:24px;border:1px solid var(--border);border-radius:14px;background:var(--surface);color:var(--text)';
  const form = document.createElement('form');
  form.noValidate = false;

  const header = document.createElement('div');
  header.className = 'row-between';
  header.style.marginBottom = '18px';
  const heading = document.createElement('div');
  const crumb = document.createElement('div');
  crumb.className = 'crumbs';
  crumb.textContent = breadcrumb;
  const title = document.createElement('h2');
  heading.append(crumb, title);
  const closeTop = document.createElement('button');
  closeTop.type = 'button';
  closeTop.className = 'icon-btn';
  closeTop.setAttribute('aria-label', 'Cerrar');
  closeTop.textContent = '×';
  closeTop.addEventListener('click', () => dialog.close());
  header.append(heading, closeTop);
  form.appendChild(header);

  const controls = new Map();
  for (const field of fields) {
    const wrapper = document.createElement('div');
    wrapper.className = 'field';
    const label = document.createElement('label');
    const control = field.type === 'textarea'
      ? document.createElement('textarea')
      : field.type === 'select'
        ? document.createElement('select')
        : document.createElement('input');
    const controlId = id + '-' + field.name;
    label.htmlFor = controlId;
    label.textContent = field.label + (field.required ? ' *' : '');
    control.id = controlId;
    control.name = field.name;
    control.className = 'input';
    if (field.type === 'textarea') {
      control.rows = field.rows || 2;
    } else if (field.type === 'select') {
      const placeholder = document.createElement('option');
      placeholder.value = '';
      placeholder.textContent = field.placeholder || 'Seleccionar…';
      control.appendChild(placeholder);
      for (const optionData of (field.options || [])) {
        const option = document.createElement('option');
        option.value = optionData.value;
        option.textContent = optionData.label;
        control.appendChild(option);
      }
    } else {
      control.type = field.type || 'text';
    }
    if (field.maxLength) control.maxLength = field.maxLength;
    if (field.required) control.required = true;
    if (field.defaultValue !== undefined) control.dataset.defaultValue = String(field.defaultValue);
    if (field.placeholder) control.placeholder = field.placeholder;
    if (field.autocomplete) control.autocomplete = field.autocomplete;
    wrapper.append(label, control);
    if (field.hint) {
      const hint = document.createElement('small');
      hint.className = 'hint';
      hint.textContent = field.hint;
      wrapper.appendChild(hint);
    }
    form.appendChild(wrapper);
    controls.set(field.name, control);
  }

  const error = document.createElement('p');
  error.className = 'err';
  error.setAttribute('role', 'alert');
  form.appendChild(error);
  const actionbar = document.createElement('div');
  actionbar.className = 'actionbar';
  const right = document.createElement('div');
  right.className = 'right';
  const cancel = document.createElement('button');
  cancel.type = 'button';
  cancel.className = 'btn btn-secondary';
  cancel.textContent = 'Cancelar';
  cancel.addEventListener('click', () => dialog.close());
  const save = document.createElement('button');
  save.type = 'submit';
  save.className = 'btn btn-primary';
  save.textContent = saveLabel || 'Guardar';
  right.append(cancel, save);
  actionbar.appendChild(right);
  form.appendChild(actionbar);
  dialog.appendChild(form);
  document.body.appendChild(dialog);

  form.addEventListener('submit', async event => {
    event.preventDefault();
    if (!form.reportValidity()) return;
    const values = {};
    for (const field of fields) values[field.name] = controls.get(field.name).value.trim();
    save.disabled = true;
    save.textContent = 'Guardando…';
    error.textContent = '';
    try {
      await onSave(values, currentItem);
      dialog.close();
    } catch (failure) {
      error.textContent = failure.message || 'No fue posible guardar el registro.';
    } finally {
      save.disabled = false;
      save.textContent = saveLabel || 'Guardar';
    }
  });

  dialog.addEventListener('click', event => {
    if (event.target === dialog) dialog.close();
  });

  return {
    open(item = null) {
      currentItem = item;
      title.textContent = item ? titleEdit : titleNew;
      error.textContent = '';
      for (const field of fields) {
        const control = controls.get(field.name);
        control.value = item?.[field.name] ?? control.dataset.defaultValue ?? '';
      }
      dialog.showModal();
      controls.get(fields[0].name)?.focus();
    },
    close() { dialog.close(); },
    setError(message) { error.textContent = message; },
    setOptions(name, options, placeholder = 'Seleccionar…') {
      const control = controls.get(name);
      if (!control || control.tagName !== 'SELECT') return;
      const selected = control.value;
      control.replaceChildren();
      const first = document.createElement('option');
      first.value = '';
      first.textContent = placeholder;
      control.appendChild(first);
      for (const optionData of options) {
        const option = document.createElement('option');
        option.value = optionData.value;
        option.textContent = optionData.label;
        control.appendChild(option);
      }
      control.value = selected;
    }
  };
}
