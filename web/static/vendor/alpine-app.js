// Orden de columnas del historial. Se define AQUÍ (carga global) y no en un
// <script> del fragmento htmx: si el script del fragmento corre después del
// MutationObserver de Alpine, x-for="ordenKeysHistorial(...)" falla con
// ReferenceError y la fila expandida sale vacía (reabrir lo arreglaba porque
// la función ya quedaba en window).
window.ORDEN_HISTORIAL = window.ORDEN_HISTORIAL || {
    expedientes: ["id_expediente", "gerencia", "superintendencia", "emisor", "documentos", "solped", "fecha_presupuesto_base", "presupuesto_base_usd", "tipo_cambio", "presupuesto_base_bs", "plan_contrataciones", "descripcion_proceso", "modalidad_contratacion", "art", "tipo_contrato", "nro_acta_apertura", "cantidad_frentes", "nro_resolucion_jd", "estatus_detalle", "observaciones", "fecha_recibido", "fecha_devuelto", "receptor", "nro_proceso", "resultados_proceso", "nro_contrato_sicac", "nro_contrato_sap", "empresa_adjudicada", "tiempo_ejecucion", "monto_adjudicado_bs", "monto_adjudicado_usd", "fecha_firma_contrato", "notas"],
    requisiciones: ["id_requisicion", "gerencia", "superintendencia", "emisor", "documentos", "descripcion_materiales", "serial_equipo", "pase_sicesma", "estatus_detalle", "observaciones_entrega", "observaciones", "fecha_recibido", "fecha_devuelto", "receptor", "notas"],
    memorandums: ["id_memorandum", "gerencia", "superintendencia", "emisor", "documentos", "asunto", "estatus_detalle", "observaciones", "fecha_recibido", "fecha_devuelto", "receptor", "notas"],
    recobros: ["id_recobro", "gerencia", "superintendencia", "emisor", "documentos", "asunto", "fecha_inicio", "fecha_final", "servicios", "beneficios", "nota_debito_reverso", "costo_servicio_usd", "estatus_detalle", "observaciones", "fecha_recibido", "fecha_devuelto", "receptor", "notas"],
    valuaciones: ["id_valuacion", "gerencia", "superintendencia", "emisor", "documentos", "solped", "presupuesto_base_bs", "presupuesto_base_usd", "tipo_cambio", "descripcion_proceso", "estatus_detalle", "observaciones", "fecha_recibido", "fecha_devuelto", "receptor", "nro_proceso", "nro_contrato_sicac", "nro_contrato_sap", "empresa_adjudicada", "tiempo_ejecucion", "monto_adjudicado_bs", "monto_adjudicado_usd", "periodo_valuacion_desde", "periodo_valuacion_hasta", "monto_valuacion", "nro_proforma", "notas"],
    aprobacion_jd: ["id_aprobacion_jd", "gerencia", "superintendencia", "emisor", "documentos", "solped", "fecha_presupuesto_base", "presupuesto_base_bs", "tipo_cambio", "presupuesto_base_usd", "plan_contrataciones", "descripcion_proceso", "cantidad_frentes", "estatus_detalle", "observaciones", "fecha_recibido", "fecha_devuelto", "receptor", "tiempo_ejecucion", "notas"],
    certificacion_bdu: ["id_certificacion_bdu", "gerencia", "superintendencia", "emisor", "documentos", "presupuesto_base_total_usd", "monto_adjudicado_total_usd", "monto_contrato", "monto_ejecutado", "monto_pagado", "estatus_detalle", "observaciones", "fecha_recibido", "fecha_devuelto", "receptor", "notas"],
    vacaciones: ["id_vacacion", "gerencia", "superintendencia", "emisor", "documentos", "anio", "cantidad_dias", "fecha_desde", "fecha_hasta", "estatus_detalle", "observaciones", "fecha_recibido", "fecha_devuelto", "receptor", "notas"],
    reposos_medicos: ["id_reposo_medico", "gerencia", "superintendencia", "emisor", "documentos", "dias_periodo", "fecha_desde", "fecha_hasta", "estatus_detalle", "observaciones", "fecha_recibido", "notas"]
};
window.ordenKeysHistorial = function (row, orden) {
    const excluidas = new Set(['observaciones', 'notas', 'fecha_creacion', 'fecha_actualizacion']);
    const claves = Object.keys(row || {}).filter(k => !k.startsWith('id_') && !excluidas.has(k));
    const enOrden = (orden || []).filter(k => claves.includes(k));
    const resto = claves.filter(k => !enOrden.includes(k)).sort();
    return enOrden.concat(resto);
};

window.AppUI = (() => {
  let activeResolve = null;
  let previousFocus = null;
  let openSequence = 0;

  function hasOpenStoreModal() {
    const stack = window.Alpine?.store?.('modals')?.stack;
    return Array.isArray(stack) && stack.length > 0;
  }

  function elements() {
    return {
      overlay: document.getElementById('app-dialog'),
      panel: document.querySelector('#app-dialog .app-dialog-panel'),
      title: document.getElementById('app-dialog-title'),
      message: document.getElementById('app-dialog-message'),
      icon: document.getElementById('app-dialog-icon'),
      inputWrap: document.getElementById('app-dialog-input-wrap'),
      inputLabel: document.getElementById('app-dialog-input-label'),
      input: document.getElementById('app-dialog-input'),
      select: document.getElementById('app-dialog-select'),
      error: document.getElementById('app-dialog-error'),
      cancel: document.getElementById('app-dialog-cancel'),
      confirm: document.getElementById('app-dialog-confirm')
    };
  }

  function close(value) {
    const el = elements();
    openSequence += 1;
    el.overlay?.classList.add('hidden');
    if (!hasOpenStoreModal()) document.body.style.overflow = '';
    previousFocus?.focus?.();
    const resolve = activeResolve;
    activeResolve = null;
    resolve?.(value);
  }

  function open(options = {}) {
    const el = elements();
    if (!el.overlay) return Promise.resolve(options.mode === 'alert' ? true : null);
    if (activeResolve) close(null);
    previousFocus = document.activeElement;
    const sequence = ++openSequence;
    const mode = options.mode || 'alert';
    const tone = options.tone || 'info';
    el.overlay.dataset.tone = tone;
    el.title.textContent = options.title || (mode === 'confirm' ? 'Confirmar acción' : mode === 'prompt' ? 'Ingresar información' : 'Aviso');
    el.message.textContent = options.message || '';
    el.icon.innerHTML = `<i class="fas ${tone === 'danger' ? 'fa-triangle-exclamation' : tone === 'warning' ? 'fa-circle-exclamation' : 'fa-circle-info'}"></i>`;
    el.cancel.classList.toggle('hidden', mode === 'alert');
    el.cancel.textContent = options.cancelLabel || 'Cancelar';
    el.confirm.textContent = options.confirmLabel || (tone === 'danger' ? 'Eliminar' : 'Aceptar');
    el.confirm.classList.toggle('btn-danger', tone === 'danger');
    el.confirm.classList.toggle('btn-primary', tone !== 'danger');
    const receivesValue = mode === 'prompt' || mode === 'select';
    el.inputWrap.classList.toggle('hidden', !receivesValue);
    el.inputLabel.textContent = options.label || 'Valor';
    el.inputLabel.htmlFor = mode === 'select' ? 'app-dialog-select' : 'app-dialog-input';
    el.input.classList.toggle('hidden', mode !== 'prompt');
    el.input.value = options.value || '';
    el.input.placeholder = options.placeholder || '';
    el.select.classList.toggle('hidden', mode !== 'select');
    el.select.replaceChildren(...(options.options || []).map(item => {
      const option = new Option(item.label, String(item.value));
      return option;
    }));
    if (mode === 'select') {
      if (options.placeholder) el.select.prepend(new Option(options.placeholder, ''));
      el.select.value = String(options.value ?? '');
    }
    const confirmDelay = Math.max(0, Number(options.confirmDelay) || 0);
    el.confirm.disabled = confirmDelay > 0;
    if (confirmDelay > 0) {
      window.setTimeout(() => {
        if (sequence === openSequence && activeResolve) el.confirm.disabled = false;
      }, confirmDelay);
    }
    el.error.textContent = '';
    el.overlay.classList.remove('hidden');
    document.body.style.overflow = 'hidden';

    return new Promise(resolve => {
      activeResolve = resolve;
      el.cancel.onclick = () => close(null);
      el.confirm.onclick = event => {
        if (el.confirm.disabled || event?.detail > 1) return;
        if (receivesValue) {
          const value = mode === 'select' ? el.select.value : el.input.value.trim();
          if (options.required && !value) {
            el.error.textContent = options.requiredMessage || 'Este campo es obligatorio.';
            (mode === 'select' ? el.select : el.input).focus();
            return;
          }
          close(value);
          return;
        }
        close(true);
      };
      // Solo cierra con click fuera si la pulsación también empezó fuera del
      // panel; si el usuario arrastra texto dentro del input y suelta fuera,
      // el click sobre el overlay no debe cerrar el diálogo.
      let pressInside = false;
      el.overlay.onmousedown = event => { pressInside = event.target !== el.overlay; };
      el.overlay.onclick = event => { if (event.target === el.overlay && mode !== 'alert' && !pressInside) close(null); };
      requestAnimationFrame(() => (receivesValue ? (mode === 'select' ? el.select : el.input) : mode === 'confirm' ? el.cancel : el.confirm).focus());
    });
  }

  document.addEventListener('keydown', event => {
    const el = elements();
    if (!el.overlay || el.overlay.classList.contains('hidden')) return;
    if (event.key === 'Escape') {
      event.preventDefault();
      close(null);
    }
    if (event.key === 'Enter' && (document.activeElement === el.input || document.activeElement === el.select)) {
      event.preventDefault();
      el.confirm.click();
    }
  });

  return {
    alert: options => open({ ...options, mode: 'alert' }),
    confirm: options => open({ ...options, mode: 'confirm' }),
    prompt: options => open({ ...options, mode: 'prompt' }),
    select: options => open({ ...options, mode: 'select' }),
    error: message => open({ mode: 'alert', title: 'No se pudo completar', message, tone: 'danger' }),
    warning: message => open({ mode: 'alert', title: 'Atención', message, tone: 'warning' })
  };
})();

// Module identifiers are resolved only through this explicit manual allowlist.
const manualModuleChapters = Object.freeze({
  expedientes: 'expedientes.md', requisiciones: 'requisiciones.md',
  memorandums: 'memorandums.md', recobros: 'recobros.md',
  valuaciones: 'valuaciones.md', aprobacion_jd: 'aprobacion-jd.md',
  certificacion_bdu: 'certificacion-bdu.md', vacaciones: 'vacaciones.md',
  reposos_medicos: 'reposos-medicos.md'
});

function abrirManualEn(path) {
  const frame = document.getElementById('manual-frame');
  if (frame) frame.src = path;
  const modals = window.Alpine?.store('modals');
  if (!modals) return;
  modals.abrirManual(document.activeElement);
}

window.abrirManual = function () {
  abrirManualEn('/manual/');
};

window.abrirAyudaModulo = function (moduleID) {
  const chapter = manualModuleChapters[moduleID];
  if (!chapter) return false;
  abrirManualEn('/manual/' + chapter);
  return true;
};

window.refrescarTabla = function () {
  if (!window.htmx) return;
  const search = document.getElementById('search');
  const sort = document.getElementById('sort-order');
  const dir = document.getElementById('sort-dir-val');
  const module = document.getElementById('active-module-val');
  const page = document.getElementById('pagina-actual-val');
  const pageSize = document.getElementById('page-size-val');
  const params = new URLSearchParams({
    q: search?.value || '', sort: sort?.value || '', dir: dir?.value || 'DESC',
    modulo: module?.value || 'expedientes', pagina: page?.value || '1',
    page_size: pageSize?.value || '10'
  });
  htmx.ajax('GET', '/api/filtrar-expedientes?' + params.toString(), '#vista-tabla');
};

// Recarga la lista de la ventana de Pendientes si está abierta (p. ej. tras
// guardar un registro como FIRMADO desde el propio modal de pendientes).
window.refrescarPendientes = function () {
  if (!window.htmx) return;
  const contenido = document.getElementById('pendientes-contenido');
  if (!contenido) return;
  const modulo = document.getElementById('pendientes-modulo')?.value || '';
  htmx.ajax('GET', '/api/pendientes' + (modulo ? '?modulo=' + encodeURIComponent(modulo) : ''), '#pendientes-contenido');
};

async function activarBaseDatos(path) {
  const response = await fetch('/api/abrir-bd', {
    method: 'POST',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
    body: 'path=' + encodeURIComponent(path)
  });
  if (!response.ok) throw new Error(await response.text());
  window.Alpine?.store('toast')?.success('Base de datos cargada');
  window.setTimeout(() => location.reload(), 600);
}

window.actualizarEstadoUndo = async function () {
  const modulo = document.getElementById('active-module-val')?.value || 'expedientes';
  try {
    const response = await fetch('/api/modulo-history-status?modulo=' + encodeURIComponent(modulo));
    const state = await response.json();
    const undo = document.getElementById('btn-module-undo');
    const redo = document.getElementById('btn-module-redo');
    if (undo) undo.disabled = !state.canUndo;
    if (redo) redo.disabled = !state.canRedo;
  } catch (_) {}
};

window.actualizarEstadoRutaProcesos = async function () {
  try {
    const response = await fetch('/api/ruta-procesos-history-status');
    const state = await response.json();
    const undo = document.getElementById('btn-ruta-undo');
    const redo = document.getElementById('btn-ruta-redo');
    if (undo) undo.disabled = !state.canUndo;
    if (redo) redo.disabled = !state.canRedo;
  } catch (_) {}
};

window.undoModuloActivo = async function (redo) {
  const modulo = document.getElementById('active-module-val')?.value || document.getElementById('active-module-val')?.dataset?.module || 'expedientes';
  const response = await fetch('/api/modulo-' + (redo ? 'redo' : 'undo'), {
    method: 'POST',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
    body: 'modulo=' + encodeURIComponent(modulo)
  });
  const result = await response.json();
  if (!response.ok || !result.success) {
    window.Alpine?.store('toast').warning(result.error || 'No hay acciones disponibles.');
    return;
  }
  window.Alpine?.store('toast').success((redo ? 'Se rehizo: ' : 'Se deshizo: ') + (result.action || 'acción'));
  window.refrescarTabla();
};

window.undoFormularioActivo = function (redo) {
  const formElement = document.querySelector('#form-expediente [x-data]');
  const form = formElement && (formElement._x_dataStack?.find(value =>
    typeof value?.undoCambio === 'function' && typeof value?.redoCambio === 'function'
  ) || window.Alpine?.$data?.(formElement));
  const action = redo ? form?.redoCambio : form?.undoCambio;
  if (typeof action === 'function') return action.call(form);

  const history = window.Alpine?.store('history');
  const ctx = history?.ctx;
  if (!ctx || ctx.kind !== 'form') return;
  const state = redo ? history.redo(ctx) : history.undo(ctx);
  if (state) window.dispatchEvent(new CustomEvent('baseaccess-history-apply', { detail: state }));
};

document.addEventListener('DOMContentLoaded', window.actualizarEstadoUndo);
document.addEventListener('htmx:afterSwap', event => {
  if (event.detail?.target?.id === 'vista-tabla') {
    window.actualizarEstadoUndo();
    window.SeleccionRegistros?.sincronizar();
  }
  if (event.detail?.target?.id === 'ruta-contenido') window.actualizarEstadoRutaProcesos();
});

document.addEventListener('alpine:init', () => {
  document.addEventListener('invalid', event => {
    event.preventDefault();
    const field = event.target;
    if (field.dataset.validationNoticeShown === 'true') return;
    field.dataset.validationNoticeShown = 'true';
    const label = field.labels?.[0]?.textContent?.trim() || field.closest('div')?.querySelector('label')?.textContent?.trim() || field.getAttribute('name') || 'Este campo';
    AppUI.warning(`${label}: ${field.validationMessage || 'revisa el valor indicado.'}`);
    field.focus();
    window.setTimeout(() => { delete field.dataset.validationNoticeShown; }, 0);
  }, true);

  document.body.addEventListener('htmx:confirm', async event => {
    if (!event.detail.question) return;
    event.preventDefault();
    const accepted = await AppUI.confirm({
      title: 'Confirmar eliminación',
      message: event.detail.question,
      tone: 'danger',
      confirmLabel: 'Eliminar'
    });
    if (accepted) event.detail.issueRequest(true);
  });

  // --- App Shell (estado global UI) ---
  // El bootstrap inline del documento valida y aplica el tema antes de que
  // Alpine inicialice la aplicación; aquí solo se consume ese valor.
  const initialTheme = document.body?.dataset.theme === 'light' ? 'light' : 'dark';
  Alpine.data('appShell', () => ({
    sidebarCollapsed: localStorage.getItem('baseaccess_sidebar_collapsed') === 'true',
    sidebarOpen: false,
    theme: initialTheme,
    _onKeydown: null,
    _onDocumentClick: null,

    init() {
      document.body.dataset.theme = this.theme;
      this._onKeydown = event => {
        if (!event.ctrlKey && !event.metaKey) return;
        const key = event.key.toLowerCase();
        const undo = key === 'z' && !event.shiftKey;
        const redo = key === 'y' || (key === 'z' && event.shiftKey);
        if (!undo && !redo) return;

        const modals = Alpine.store('modals');
        if (modals.tiene('modal-ruta')) {
          event.preventDefault();
          const action = redo ? window.redoRutaProcesos : window.undoRutaProcesos;
          if (typeof action === 'function') action();
          return;
        }
        if (modals.tiene('form-modal')) {
          event.preventDefault();
          window.undoFormularioActivo(redo);
          return;
        }
        if (event.target?.closest?.('input, textarea, select, [contenteditable]:not([contenteditable="false"])')) return;

        event.preventDefault();
        window.undoModuloActivo(redo);
      };
      this._onDocumentClick = event => {
        if (event.target.closest('#app-sidebar') || event.target.closest('.mobile-menu-toggle') || event.target.closest('.sort-picker')) return;
        if (window.matchMedia('(max-width: 800px)').matches) {
          this.sidebarOpen = false;
          return;
        }
        if (!this.sidebarCollapsed) {
          this.sidebarCollapsed = true;
          localStorage.setItem('baseaccess_sidebar_collapsed', 'true');
        }
      };
      document.addEventListener('keydown', this._onKeydown);
      document.addEventListener('click', this._onDocumentClick);
      this._revisarBDRecientesAlArranque();
    },

    async _revisarBDRecientesAlArranque() {
      if (window.PAGE_DATA && window.PAGE_DATA.hasDB) return;
      try {
        const res = await fetch('/api/bd-recientes');
        const data = await res.json();
        if (!data || !data.success || !Array.isArray(data.recientes)) return;
        // Con 2+ BDs recientes se muestra el selector para elegir cuál abrir;
        // con 0 o 1 la autoapertura la hace el backend.
        if (data.recientes.length >= 2) {
          Alpine.store('modals').abrir('modal-recientes');
        }
      } catch (e) { /* sin soporte del backend: silencioso */ }
    },

    destroy() {
      document.removeEventListener('keydown', this._onKeydown);
      document.removeEventListener('click', this._onDocumentClick);
    },

    toggleSidebar() {
      if (window.matchMedia('(max-width: 767px)').matches) {
        this.sidebarOpen = !this.sidebarOpen;
        return;
      }
      this.sidebarCollapsed = !this.sidebarCollapsed;
      localStorage.setItem('baseaccess_sidebar_collapsed', this.sidebarCollapsed);
    },

    setTheme(theme) {
      this.theme = theme === 'light' ? 'light' : 'dark';
      document.body.dataset.theme = this.theme;
      localStorage.setItem('baseaccess_theme', this.theme);
    },

    async abrirBaseDatos() {
      const nativeOpen = window.go?.main?.App?.AbrirDialogoBD;
      if (typeof nativeOpen === 'function') {
        let path;
        try {
          path = await nativeOpen();
        } catch (err) {
          Alpine.store('toast').warning('No se pudo usar el selector nativo. Se abrirá el selector del navegador.');
          console.warn('AbrirDialogoBD falló; usando carga HTML:', err);
          this._abrirSelectorArchivo();
          return;
        }
        if (!path) return;
        try {
          await activarBaseDatos(path);
        } catch (err) {
          Alpine.store('toast').error('Error al abrir BD: ' + err.message);
        }
        return;
      }
      this._abrirSelectorArchivo();
    },

    _abrirSelectorArchivo() {
      const input = document.getElementById('dbfile');
      if (!input) return;
      input.value = '';
      input.onchange = () => {
        const file = input.files?.[0];
        if (file) this.abrirArchivo(file);
      };
      input.click();
    },

    async abrirArchivo(file) {
      try {
        const body = new FormData();
        const nombre = file.name || (file.path ? file.path.split(/[\\/]/).pop() : '') || 'baseaccess.db';
        body.append('dbfile', file, nombre);
        const res = await fetch('/api/abrir-bd', { method: 'POST', body });
        if (!res.ok) throw new Error(await res.text());
        Alpine.store('toast').success('Base de datos cargada');
        window.setTimeout(() => location.reload(), 600);
      } catch (err) {
        Alpine.store('toast').error('Error al abrir BD: ' + err.message);
      }
    }
  }));

  // --- Global Stores ---
  Alpine.store('modals', {
    stack: [],
    manualTrigger: null,
    manualFrame: null,
    manualDocuments: new WeakSet(),

    get abierto() { return this.stack.length > 0; },

    abrir(id) {
      if (this.stack.includes(id)) return;
      this.stack.push(id);
      document.body.style.overflow = 'hidden';
    },

    cerrar(id) {
      const idx = this.stack.lastIndexOf(id);
      if (idx >= 0) this.stack.splice(idx, 1);
      if (this.stack.length === 0) document.body.style.overflow = '';
    },

    abrirManual(trigger) {
      this.manualTrigger = trigger instanceof HTMLElement ? trigger : null;
      this.abrir('manual-modal');
      const frame = document.getElementById('manual-frame');
      if (frame && this.manualFrame !== frame) {
        this.manualFrame = frame;
        frame.addEventListener('load', () => this._bindManualDocument(), { once: false });
      }
      this._bindManualDocument();
      Alpine.nextTick(() => document.querySelector('#manual-modal [data-manual-close]')?.focus());
    },

    _bindManualDocument() {
      const doc = this.manualFrame?.contentDocument;
      if (!doc || this.manualDocuments.has(doc)) return;
      this.manualDocuments.add(doc);
      doc.addEventListener('keydown', event => {
        if (event.key === 'Escape') { event.preventDefault(); this.cerrarManual(); return; }
        if (event.key !== 'Tab') return;
        const focusable = [...doc.querySelectorAll('a[href], button, input, select, textarea, [tabindex]:not([tabindex="-1"])')].filter(el => !el.disabled);
        if (!focusable.length) return;
        const index = focusable.indexOf(doc.activeElement);
        if ((event.shiftKey && index === 0) || (!event.shiftKey && index === focusable.length - 1)) {
          event.preventDefault();
          document.querySelector('#manual-modal [data-manual-close]')?.focus();
        }
      });
    },

    enfocarManual() {
      const doc = this.manualFrame?.contentDocument;
      const focusable = [...(doc?.querySelectorAll('a[href], button, input, select, textarea, [tabindex]:not([tabindex="-1"])') || [])];
      (focusable.at(-1) || doc?.body)?.focus();
    },

    cerrarManual() {
      this.cerrar('manual-modal');
      const trigger = this.manualTrigger;
      this.manualTrigger = null;
      if (trigger?.isConnected) requestAnimationFrame(() => trigger.focus());
    },

    toggle(id) {
      this.tiene(id) ? this.cerrar(id) : this.abrir(id);
    },

    tiene(id) {
      return this.stack.includes(id);
    },

    cerrarClickFuera(e, id) {
      if (e.target === e.currentTarget) {
        this.cerrar(id);
      }
    }
  });

  Alpine.store('toast', {
    mostrar(msg, tipo = 'info') {
      const el = document.createElement('div');
      el.className = 'toast ' + tipo;
      el.setAttribute('role', tipo === 'error' ? 'alert' : 'status');
      const text = document.createElement('span');
      text.textContent = msg;
      const close = document.createElement('button');
      close.type = 'button';
      close.className = 'toast-close';
      close.setAttribute('aria-label', 'Cerrar notificación');
      close.innerHTML = '&times;';
      close.onclick = () => el.remove();
      el.append(text, close);
      document.getElementById('toast-container')?.appendChild(el);
      requestAnimationFrame(() => el.classList.add('show'));
      setTimeout(() => {
        el.classList.remove('show');
        setTimeout(() => el.remove(), 300);
      }, 3000);
    },

    error(msg) { this.mostrar(msg, 'error'); },
    success(msg) { this.mostrar(msg, 'success'); },
    info(msg) { this.mostrar(msg, 'info'); },
    warning(msg) { this.mostrar(msg, 'warning'); }
  });

  Alpine.store('history', {
    limit: 40,
    ctx: null,
    memory: {},
    key(ctx) {
      return `baseaccess_history_${ctx.kind || 'form'}_${ctx.modulo || 'expedientes'}_${ctx.id || 'new'}`;
    },
    load(ctx) {
      return this.memory[this.key(ctx)] || { undo: [], redo: [] };
    },
    save(ctx, data) {
      this.memory[this.key(ctx)] = data;
      this.ctx = ctx;
    },
    clear(ctx) { delete this.memory[this.key(ctx)]; },
    snapshot(ctx, state) {
      const data = this.load(ctx);
      const last = data.undo[data.undo.length - 1];
      const payload = JSON.stringify(state);
      if (last === payload) return;
      data.undo.push(payload);
      if (data.undo.length > this.limit) data.undo.shift();
      data.redo = [];
      this.save(ctx, data);
    },
    undo(ctx) {
      const data = this.load(ctx);
      if (data.undo.length <= 1) return null;
      const current = data.undo.pop();
      data.redo.push(current);
      this.save(ctx, data);
      return JSON.parse(data.undo[data.undo.length - 1]);
    },
    redo(ctx) {
      const data = this.load(ctx);
      if (!data.redo.length) return null;
      const next = data.redo.pop();
      data.undo.push(next);
      this.save(ctx, data);
      return JSON.parse(next);
    }
  });

  // --- Fijados (Pines / Acceso Rápido) ---
  const moduloNombres = Object.freeze({
    expedientes: 'Control Docs. Presidencia', requisiciones: 'Requisición de Materiales',
    memorandums: 'Memorándums', recobros: 'Recobros', valuaciones: 'Valuaciones',
    aprobacion_jd: 'Aprobación JD', certificacion_bdu: 'Certificación BDU',
    vacaciones: 'Vacaciones', reposos_medicos: 'Reposos Médicos'
  });
  window.moduloNombre = function (modulo) {
    return moduloNombres[modulo] || modulo || 'expedientes';
  };
  window.actualizarTituloFormulario = function (modulo, id) {
    const titulo = document.getElementById('form-titulo');
    if (!titulo) return;
    const nombre = window.moduloNombre(modulo);
    const registroID = id == null ? '' : String(id).trim();
    titulo.textContent = registroID ? 'Editar ' + nombre + ' #' + registroID : nombre;
  };
  window.abrirFormularioCargado = function (modulo, id, exitoso) {
    if (!exitoso) return;
    window.actualizarTituloFormulario(modulo, id);
    window.Alpine?.store('modals')?.abrir('form-modal');
  };
  window.actualizarTituloHistorial = function (id) {
    const titulo = document.getElementById('historial-titulo');
    if (!titulo) return;
    const icono = document.createElement('i');
    icono.className = 'fas fa-hourglass-half mr-1';
    titulo.replaceChildren(icono, document.createTextNode(' Historial #' + String(id)));
  };

  Alpine.store('fijados', {
    lista: [],

    init() {
      try {
        this.lista = JSON.parse(localStorage.getItem('sidebarFrecuentes') || '[]');
      } catch (e) {
        this.lista = [];
      }
      if (window.PAGE_DATA && window.PAGE_DATA.hasDB) this.validarContraBD();
    },

    guardar() {
      try {
        localStorage.setItem('sidebarFrecuentes', JSON.stringify(this.lista));
      } catch (e) {}
    },

    toggle(id, solped, modulo) {
      modulo = modulo || 'expedientes';
      const idx = this.lista.findIndex(i => Number(i.id) === Number(id) && i.modulo === modulo);
      let fijado = false;
      if (idx >= 0) {
        this.lista.splice(idx, 1);
      } else {
        this.lista.unshift({ id: Number(id), solped: solped || '', modulo });
        fijado = true;
      }
      this.guardar();
      Alpine.store('toast')?.success(fijado ? 'Registro fijado en Acceso Rápido' : 'Registro desfijado');
      return fijado;
    },

    estaFijado(id, modulo) {
      modulo = modulo || 'expedientes';
      return this.lista.some(i => Number(i.id) === Number(id) && i.modulo === modulo);
    },

    eliminar(idx) {
      this.lista.splice(idx, 1);
      this.guardar();
    },

    _idColumna(modulo) {
      const map = {
        expedientes: 'id_expediente', requisiciones: 'id_requisicion', memorandums: 'id_memorandum',
        recobros: 'id_recobro', valuaciones: 'id_valuacion', aprobacion_jd: 'id_aprobacion_jd',
        certificacion_bdu: 'id_certificacion_bdu', vacaciones: 'id_vacacion', reposos_medicos: 'id_reposo_medico'
      };
      return map[modulo] || 'id_expediente';
    },

    async _existeEnBD(item) {
      const modulo = item.modulo || 'expedientes';
      const url = '/api/cargar-expediente?modulo=' + encodeURIComponent(modulo) + '&id=' + encodeURIComponent(item.id);
      let res;
      try {
        res = await fetch(url);
      } catch (_) {
        return null;
      }
      if (!res.ok) return false;
      // El endpoint responde 200 con un formulario vacío si el registro no
      // existe (o pertenece a otra hoja), así que se verifica que el campo
      // oculto del ID traiga el valor esperado.
      const html = await res.text();
      const doc = new DOMParser().parseFromString(html, 'text/html');
      const input = doc.getElementById('f-' + this._idColumna(modulo));
      return Boolean(input) && String(input.value) === String(item.id);
    },

    async validarContraBD() {
      if (!this.lista.length) return;
      if (!window.PAGE_DATA || !window.PAGE_DATA.hasDB) return;
      if (this._validando) return;
      this._validando = true;
      try {
        const vigentes = [];
        for (const item of this.lista) {
          const existe = await this._existeEnBD(item);
          // null (fallo de red) no borra el fijado para no perder datos
          // ante errores transitorios; false sí lo descarta.
          if (existe !== false) vigentes.push(item);
        }
        if (vigentes.length !== this.lista.length) {
          this.lista = vigentes;
          this.guardar();
          Alpine.store('toast')?.info('Se quitaron fijados que ya no existen en la base de datos.');
        }
      } finally {
        this._validando = false;
      }
    }
  });
  Alpine.store('fijados').init();
  Alpine.data('fijados', () => ({
    get lista() { return Alpine.store('fijados').lista; },
    _prevOpen: false,

    init() {
      if (!this.$el.closest('#modal-frecuentes')) return;
      this.$watch('$store.modals.stack', () => {
        const open = Alpine.store('modals').tiene('modal-frecuentes');
        if (open && !this._prevOpen) Alpine.store('fijados').validarContraBD();
        this._prevOpen = open;
      });
    },

    toggle(id, solped, modulo) {
      Alpine.store('fijados').toggle(id, solped, modulo);
    },

    estaFijado(id, modulo) {
      return Alpine.store('fijados').estaFijado(id, modulo);
    },

    eliminar(idx) {
      Alpine.store('fijados').eliminar(idx);
    },

    moduloNombre(modulo) {
      return window.moduloNombre(modulo);
    },

    async abrirRegistro(item) {
      try {
        const url = '/api/cargar-expediente?modulo=' + encodeURIComponent(item.modulo || 'expedientes') + '&id=' + encodeURIComponent(item.id);
        const done = new Promise(resolve => {
          document.addEventListener('htmx:afterRequest', event => {
            if (event.detail?.requestConfig?.path !== url) return;
            resolve(Boolean(event.detail?.successful));
          });
        });
        htmx.ajax('GET', url, { target: '#form-expediente' }).catch(() => {});
        if (!(await done)) throw new Error('No se pudo cargar el registro.');
        Alpine.store('modals').cerrar('modal-frecuentes');
        Alpine.store('modals').abrir('form-modal');
      } catch (err) {
        Alpine.store('toast').error(err.message || 'No se pudo cargar el registro.');
      }
    }
  }));

  // --- BD Recientes ---
  Alpine.data('bdRecientes', () => ({
    lista: [],

    init() {
      this.cargar();
      if (window.PAGE_DATA && window.PAGE_DATA.hasDB && window.PAGE_DATA.dbPath) {
        const path = window.PAGE_DATA.dbPath;
        const nombre = path.split('/').pop().split('\\').pop() || path;
        const idx = this.lista.findIndex(r => r.path === path);
        if (idx >= 0) this.lista.splice(idx, 1);
        this.lista.unshift({ nombre, path, timestamp: Date.now() });
        if (this.lista.length > 5) this.lista = this.lista.slice(0, 5);
        this.guardar();
      } else if (this.lista.length === 1 && !(window.PAGE_DATA && window.PAGE_DATA.hasDB)) {
        this.abrir(this.lista[0].path);
      }
    },

    async cargar() {
      try {
        const res = await fetch('/api/bd-recientes');
        const data = await res.json();
        if (data && data.success && Array.isArray(data.recientes)) {
          this.lista = data.recientes.map(r => ({
            nombre: r.nombre || (r.path ? r.path.split('/').pop().split('\\').pop() : r.path),
            path: r.path,
            timestamp: Date.now()
          }));
          return;
        }
      } catch (e) { /* backend sin soporte: se usa la lista local */ }
      try {
        this.lista = JSON.parse(localStorage.getItem('baseaccess_recientes') || '[]');
      } catch (e) { this.lista = []; }
    },

    guardar() {
      localStorage.setItem('baseaccess_recientes', JSON.stringify(this.lista));
    },

    registrar(nombre, path) {
      if (!nombre || !path) return;
      const idx = this.lista.findIndex(r => r.path === path);
      if (idx >= 0) this.lista.splice(idx, 1);
      this.lista.unshift({ nombre, path, timestamp: Date.now() });
      if (this.lista.length > 5) this.lista = this.lista.slice(0, 5);
      this.guardar();
    },

    async abrir(path) {
      if (!path) return;
      try {
        await activarBaseDatos(path);
      } catch (err) {
        Alpine.store('toast').error('Error al abrir BD: ' + err.message);
        this.eliminarPorPath(path);
      }
    },

    eliminarPorIndex(idx) {
      const item = this.lista[idx];
      this.lista.splice(idx, 1);
      this.guardar();
      if (item) this.eliminarEnServidor(item.path);
    },

    eliminarPorPath(path) {
      this.lista = this.lista.filter(r => r.path !== path);
      this.guardar();
      this.eliminarEnServidor(path);
    },

    eliminarEnServidor(path) {
      if (!path) return;
      const body = new URLSearchParams({ path });
      fetch('/api/bd-recientes/eliminar', {
        method: 'POST',
        headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
        body: body.toString()
      })
        .then(res => res.json())
        .then(data => {
          if (data && !data.success) {
            Alpine.store('toast').error('No se pudo quitar de recientes: ' + (data.error || 'error desconocido'));
          }
        })
        .catch(err => {
          Alpine.store('toast').error('No se pudo quitar de recientes: ' + err.message);
        });
    }
  }));

  // --- Botonera de módulos (reordenable con arrastre, orden persistente) ---
  Alpine.data('botoneraModulos', () => ({
    ordenKey: 'baseaccess_modulo_orden',

    init() {
      this.$nextTick(() => this.aplicarOrden());
    },

    aplicarOrden() {
      const flex = document.querySelector('#modulo-botones .flex');
      if (!flex) return;
      const botones = Array.from(flex.querySelectorAll('.btn-mod'));
      if (!botones.length) return;
      let orden = null;
      try { orden = JSON.parse(localStorage.getItem(this.ordenKey)); } catch (e) { orden = null; }
      if (!Array.isArray(orden) || !orden.length) {
        this.guardarOrden(botones.map(b => b.dataset.module));
        return;
      }
      const porClave = new Map(botones.map(b => [b.dataset.module, b]));
      const ordenados = orden.map(k => porClave.get(k)).filter(Boolean);
      const restantes = botones.filter(b => !orden.includes(b.dataset.module));
      ordenados.push(...restantes);
      ordenados.forEach(b => flex.appendChild(b));
      this.guardarOrden(ordenados.map(b => b.dataset.module));
    },

    guardarOrden(orden) {
      try { localStorage.setItem(this.ordenKey, JSON.stringify(orden)); } catch (e) {}
    },

    moverModulo(modulo, direction) {
      const flex = document.querySelector('#modulo-botones .flex');
      if (!flex) return;
      const botones = Array.from(flex.querySelectorAll('.btn-mod'));
      const idx = botones.findIndex(b => b.dataset.module === modulo);
      if (idx < 0) return;
      const nuevo = idx + direction;
      if (nuevo < 0 || nuevo >= botones.length) return;
      const [mover] = botones.splice(idx, 1);
      botones.splice(nuevo, 0, mover);
      botones.forEach(b => flex.appendChild(b));
      this.guardarOrden(botones.map(b => b.dataset.module));
      Alpine.store('toast')?.success('Orden de módulos actualizado');
    }
  }));

  // --- Papelera de registros eliminados ---
  Alpine.data('papelera', () => ({
    items: [],
    cargando: false,
    _prevOpen: false,

    init() {
      this.$watch('$store.modals.stack', () => {
        const open = Alpine.store('modals').tiene('modal-papelera');
        if (open && !this._prevOpen) this.cargar();
        this._prevOpen = open;
      });
    },

    async cargar() {
      this.cargando = true;
      try {
        const res = await fetch('/api/papelera-listar');
        const data = await res.json();
        if (!res.ok || !data.success) throw new Error(data.error || 'No se pudo cargar la papelera');
        this.items = data.items || [];
      } catch (err) {
        Alpine.store('toast').error(err.message || 'No se pudo cargar la papelera.');
      } finally {
        this.cargando = false;
      }
    },

    async restaurar(item) {
      const nombre = item.identificador || ('#' + item.id);
      const aceptado = await AppUI.confirm({
        title: 'Restaurar registro',
        message: `¿Restaurar “${nombre}”? El registro volverá al módulo ${item.modulo_nombre || item.modulo} con sus documentos.`,
        confirmLabel: 'Restaurar'
      });
      if (!aceptado) return;
      try {
        const res = await fetch('/api/papelera-restaurar', {
          method: 'POST',
          headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
          body: 'id=' + encodeURIComponent(item.id)
        });
        const data = await res.json();
        if (!res.ok || !data.success) throw new Error(data.error || 'No se pudo restaurar');
        Alpine.store('toast').success('Registro restaurado correctamente');
        await this.cargar();
        window.refrescarTabla();
      } catch (err) {
        Alpine.store('toast').error(err.message || 'No se pudo restaurar el registro.');
      }
    },

    async borrar(item) {
      const nombre = item.identificador || ('#' + item.id);
      const aceptado = await AppUI.confirm({
        title: 'Borrar definitivamente',
        message: `¿Borrar definitivamente “${nombre}”? Esta acción no se puede deshacer.`,
        tone: 'danger',
        confirmLabel: 'Borrar definitivamente'
      });
      if (!aceptado) return;
      try {
        const res = await fetch('/api/papelera-borrar', {
          method: 'POST',
          headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
          body: 'id=' + encodeURIComponent(item.id)
        });
        const data = await res.json();
        if (!res.ok || !data.success) throw new Error(data.error || 'No se pudo borrar');
        Alpine.store('toast').success('Registro borrado definitivamente');
        await this.cargar();
        window.refrescarTabla();
      } catch (err) {
        Alpine.store('toast').error(err.message || 'No se pudo borrar el registro.');
      }
    }
  }));

  // --- Hojas / Años ---
  Alpine.data('hojasManager', () => ({
    hojas: [],
    activaId: null,
    nombreNuevo: '',
    copiarCatalogos: true,
    cargando: false,
    editId: null,
    editNombre: '',
    _prevOpen: false,

    init() {
      this.$watch('$store.modals.stack', () => {
        const open = Alpine.store('modals').tiene('modal-hojas');
        if (open && !this._prevOpen) this.cargar();
        if (!open) {
          this.editId = null;
          this.editNombre = '';
        }
        this._prevOpen = open;
      });
    },

    etiqueta(h) {
      return (h && h.nombre) ? h.nombre : ('Hoja ' + (h ? h.anio : ''));
    },

    async cargar() {
      this.cargando = true;
      try {
        const res = await fetch('/api/hojas');
        const data = await res.json();
        if (!res.ok || !data.success) throw new Error(data.error || 'No se pudieron cargar las hojas');
        this.hojas = data.hojas || [];
        this.activaId = data.activa != null ? data.activa : null;
      } catch (err) {
        Alpine.store('toast').error(err.message || 'No se pudieron cargar las hojas.');
      } finally {
        this.cargando = false;
      }
    },

    async activar(h) {
      if (!h || h.id == null) return;
      try {
        const res = await fetch('/api/hojas/activar', {
          method: 'POST',
          headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
          body: 'id=' + encodeURIComponent(h.id)
        });
        const data = await res.json();
        if (!res.ok || !data.success) throw new Error(data.error || 'No se pudo activar la hoja');
        Alpine.store('toast').success('Hoja «' + this.etiqueta(h) + '» activada');
        window.setTimeout(() => location.reload(), 600);
      } catch (err) {
        Alpine.store('toast').error(err.message || 'No se pudo activar la hoja.');
      }
    },

    async crear() {
      const nombre = String(this.nombreNuevo || '').trim();
      if (!nombre) {
        Alpine.store('toast').error('El nombre de la hoja es obligatorio.');
        return;
      }
      const copiarDesde = this.copiarCatalogos ? (this.activaId != null ? this.activaId : 0) : 0;
      try {
        const res = await fetch('/api/hojas/crear', {
          method: 'POST',
          headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
          body: 'nombre=' + encodeURIComponent(nombre) + '&copiar_desde=' + encodeURIComponent(copiarDesde)
        });
        const data = await res.json();
        if (!res.ok || !data.success) throw new Error(data.error || 'No se pudo crear la hoja');
        Alpine.store('toast').success('Hoja «' + nombre + '» creada');
        this.nombreNuevo = '';
        window.setTimeout(() => location.reload(), 600);
      } catch (err) {
        Alpine.store('toast').error(err.message || 'No se pudo crear la hoja.');
      }
    },

    async eliminar(h) {
      if (!h || h.id == null) return;
      if (h.id === this.activaId) {
        Alpine.store('toast').error('No se puede eliminar la hoja activa; active otra primero.');
        return;
      }
      const aceptado = await AppUI.confirm({
        title: 'Eliminar hoja',
        message: '¿Eliminar la hoja «' + this.etiqueta(h) + '»? No puede tener registros.',
        confirmLabel: 'Eliminar hoja'
      });
      if (!aceptado) return;
      try {
        const res = await fetch('/api/hojas/eliminar', {
          method: 'POST',
          headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
          body: 'id=' + encodeURIComponent(h.id)
        });
        const data = await res.json();
        if (!res.ok || !data.success) throw new Error(data.error || 'No se pudo eliminar la hoja');
        Alpine.store('toast').success('Hoja «' + this.etiqueta(h) + '» eliminada');
        window.setTimeout(() => location.reload(), 600);
      } catch (err) {
        Alpine.store('toast').error(err.message || 'No se pudo eliminar la hoja.');
      }
    },

    editar(h) {
      if (!h || h.id == null || h.id === this.activaId) return;
      this.editId = h.id;
      this.editNombre = h.nombre ? h.nombre : ('Año ' + h.anio);
      this.$nextTick(() => {
        const input = document.querySelector('#modal-hojas input[type="text"].input-xs');
        if (input) input.focus();
      });
    },

    cancelarEdicion() {
      this.editId = null;
      this.editNombre = '';
    },

    async guardar(h) {
      const nombre = String(this.editNombre || '').trim();
      if (!nombre) {
        Alpine.store('toast').error('El nombre de la hoja es obligatorio.');
        return;
      }
      try {
        const res = await fetch('/api/hojas/renombrar', {
          method: 'POST',
          headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
          body: 'id=' + encodeURIComponent(h.id) + '&nombre=' + encodeURIComponent(nombre)
        });
        const data = await res.json();
        if (!res.ok || !data.success) throw new Error(data.error || 'No se pudo renombrar la hoja');
        Alpine.store('toast').success('Hoja renombrada a «' + nombre + '»');
        this.editId = null;
        this.editNombre = '';
        await this.cargar();
      } catch (err) {
        Alpine.store('toast').error(err.message || 'No se pudo renombrar la hoja.');
      }
    }
  }));

  // --- Controles de orden (sort) de la tabla ---
  Alpine.data('sortControls', () => ({
    sortOrder: 'estatus',

    init() {
      const el = document.getElementById('sort-order');
      if (el) this.sortOrder = el.value || 'estatus';
    },

    onSortChange() {
      const el = document.getElementById('sort-order');
      if (el) this.sortOrder = el.value;
    }
  }));

  // --- Selección múltiple de registros ---
  window.SeleccionRegistros = {
    ids: new Set(),

    sincronizar() {
      const cbs = Array.from(document.querySelectorAll('.fila-check'));
      cbs.forEach(cb => {
        cb.checked = this.ids.has(String(cb.dataset.id));
      });
      const todas = document.getElementById('seleccion-todas');
      if (todas) todas.checked = cbs.length > 0 && cbs.every(cb => cb.checked);
      this.actualizar();
    },

    actualizar() {
      const bar = document.getElementById('seleccion-bar');
      const total = document.getElementById('seleccion-total');
      if (total) total.textContent = String(this.ids.size);
      if (bar) bar.classList.toggle('hidden', this.ids.size === 0);
    },

    alternar(id, checked) {
      const key = String(id);
      if (checked) this.ids.add(key);
      else this.ids.delete(key);
      this.actualizar();
    },

    alternarTodas(checked) {
      document.querySelectorAll('.fila-check').forEach(cb => {
        cb.checked = checked;
        if (checked) this.ids.add(String(cb.dataset.id));
        else this.ids.delete(String(cb.dataset.id));
      });
      this.actualizar();
    },

    limpiar() {
      this.ids.clear();
      this.sincronizar();
    },

    async borrarSeleccion() {
      const ids = Array.from(this.ids).map(Number);
      if (!ids.length) return;
      const modulo = document.getElementById('active-module-val')?.value || 'expedientes';
      const aceptado = await AppUI.confirm({
        title: 'Borrar selección',
        message: `¿Mover ${ids.length} registro(s) a la papelera?`,
        tone: 'danger',
        confirmLabel: 'Borrar'
      });
      if (!aceptado) return;
      try {
        const res = await fetch('/api/eliminar-seleccion?modulo=' + encodeURIComponent(modulo), {
          method: 'POST',
          headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
          body: 'ids=' + encodeURIComponent(JSON.stringify(ids))
        });
        const data = await res.json();
        if (!res.ok || !data.success) throw new Error(data.error || 'No se pudo borrar la selección');
        Alpine.store('toast').success(data.message || 'Registros movidos a la papelera');
        this.limpiar();
        window.refrescarTabla();
        window.actualizarEstadoUndo?.();
      } catch (err) {
        Alpine.store('toast').error(err.message || 'No se pudo borrar la selección.');
      }
    },

    exportarSeleccion() {
      const ids = Array.from(this.ids);
      if (!ids.length) return;
      const modulo = document.getElementById('active-module-val')?.value || 'expedientes';
      const form = document.createElement('form');
      form.method = 'GET';
      form.action = '/api/exportar-excel';
      form.hidden = true;
      const mod = document.createElement('input');
      mod.type = 'hidden';
      mod.name = 'modulo';
      mod.value = modulo;
      const idsInput = document.createElement('input');
      idsInput.type = 'hidden';
      idsInput.name = 'ids';
      idsInput.value = ids.join(',');
      form.append(mod, idsInput);
      document.body.appendChild(form);
      form.submit();
      form.remove();
    },

    async duplicarSeleccion() {
      const ids = Array.from(this.ids);
      if (!ids.length) return;
      const modulo = document.getElementById('active-module-val')?.value || 'expedientes';
      const aceptado = await AppUI.confirm({
        title: 'Duplicar selección',
        message: `¿Crear una copia de ${ids.length} registro(s)?`,
        tone: 'warning',
        confirmLabel: 'Duplicar'
      });
      if (!aceptado) return;

      let correctos = 0;
      const errores = [];
      for (const id of ids) {
        try {
          const response = await fetch('/api/duplicar-expediente?modulo=' + encodeURIComponent(modulo), {
            method: 'POST',
            headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
            body: 'id=' + encodeURIComponent(id)
          });
          const data = await response.json();
          if (!response.ok || !data.success) {
            errores.push(data.error || `registro #${id}`);
            continue;
          }
          correctos += 1;
        } catch (_) {
          errores.push(`registro #${id}`);
        }
      }

      this.limpiar();
      window.refrescarTabla();
      window.refrescarPendientes?.();
      if (errores.length) {
        Alpine.store('toast').warning(`${correctos} registro(s) duplicado(s); ${errores.length} no se pudieron duplicar.`);
      } else {
        Alpine.store('toast').success(`${correctos} registro(s) duplicado(s).`);
      }
    }
  };

  document.addEventListener('change', event => {
    const cb = event.target;
    if (!cb || typeof cb.matches !== 'function') return;
    if (cb.matches('.fila-check')) {
      window.SeleccionRegistros.alternar(cb.dataset.id, cb.checked);
      return;
    }
    if (cb.matches('#seleccion-todas')) {
      window.SeleccionRegistros.alternarTodas(cb.checked);
    }
  }, true);

  window.nukearBD = async function () {
    const primero = await AppUI.confirm({
      title: 'Vaciar base de datos (Nukear)',
      message: 'Esto vaciará TODOS los registros de los 9 módulos. Los catálogos se conservan y cada registro se guarda en la papelera, donde podrá restaurarse.',
      tone: 'danger',
      confirmLabel: 'Vaciar todo'
    });
    if (!primero) return;
    const segundo = await AppUI.confirm({
      title: 'Confirmar vaciado',
      message: '¿Estás seguro de vaciar todos los registros?',
      tone: 'danger',
      confirmLabel: 'Vaciar todo',
      confirmDelay: 500
    });
    if (!segundo) return;
    try {
      const res = await fetch('/api/nukear-bd', { method: 'POST' });
      const data = await res.json();
      if (!res.ok || !data.success) throw new Error(data.error || 'No se pudo vaciar la base de datos');
      Alpine.store('toast').success(data.message || 'Base de datos vaciada');
      const papelera = document.querySelector('[x-data="papelera"]');
      if (papelera) window.Alpine?.$data?.(papelera)?.cargar?.();
      window.refrescarTabla();
      window.actualizarEstadoUndo?.();
    } catch (err) {
      Alpine.store('toast').error(err.message || 'No se pudo vaciar la base de datos.');
    }
  };

  window.crearBDAnio = async function () {
    const anio = await AppUI.prompt({
      title: 'Nueva base de datos por año',
      label: 'Año (4 dígitos)',
      placeholder: 'Ej. 2027',
      required: true,
      requiredMessage: 'Ingresa un año de 4 dígitos.'
    });
    if (!anio) return;
    const valor = String(anio).trim();
    if (!/^\d{4}$/.test(valor)) {
      AppUI.warning('El año debe tener exactamente 4 dígitos (ej. 2027).');
      return;
    }
    try {
      const res = await fetch('/api/crear-bd-anio', {
        method: 'POST',
        headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
        body: 'anio=' + encodeURIComponent(valor)
      });
      const data = await res.json();
      if (!res.ok || !data.success) throw new Error(data.error || 'No se pudo crear la base de datos');
      Alpine.store('toast').success('Base de datos del año ' + valor + ' creada y abierta');
      setTimeout(() => location.reload(), 600);
    } catch (err) {
      Alpine.store('toast').error(err.message || 'No se pudo crear la base de datos.');
    }
  };

  // --- Sumas (Calculadora) ---
  Alpine.data('calculadoraSumas', () => ({
    filas: [{ valor: '' }],
    resultado: 0,
    fijados: [],

    onInput(idx, event) {
      const input = event.target;
      let raw = input.value;

      raw = raw.replace(/[^0-9.,-]/g, '');
      const lastComma = raw.lastIndexOf(',');
      const lastDot = raw.lastIndexOf('.');
      let intRaw, decRaw, sep;
      if (lastComma > lastDot) {
        sep = ',';
        intRaw = raw.slice(0, lastComma);
        decRaw = raw.slice(lastComma + 1);
      } else if (lastDot > lastComma) {
        sep = '.';
        intRaw = raw.slice(0, lastDot);
        decRaw = raw.slice(lastDot + 1);
      } else {
        intRaw = raw;
        decRaw = '';
        sep = '';
      }
      intRaw = intRaw.replace(/[.,]/g, '');
      let isNeg = intRaw.startsWith('-') ? '-' : '';
      intRaw = intRaw.replace(/-/g, '').replace(/\D/g, '');
      decRaw = decRaw.replace(/\D/g, '').slice(0, 2);

      raw = sep ? isNeg + intRaw + ',' + decRaw : isNeg + intRaw;
      input.value = raw;
      this.filas[idx].valor = raw;
      this.calcular();
    },

    onBlur(idx, event) {
      const raw = event.target.value;
      const clean = raw.replace(/\./g, '').replace(',', '.');
      const num = parseFloat(clean);
      if (!isNaN(num) && isFinite(num)) {
        const formatted = num.toLocaleString('es-ES', { minimumFractionDigits: 0, maximumFractionDigits: 2 });
        event.target.value = formatted;
        this.filas[idx].valor = formatted;
        this.calcular();
      }
    },

    calcular() {
      this.resultado = this.filas.reduce((sum, f) => {
        const clean = String(f.valor || '').replace(/\./g, '').replace(',', '.');
        const v = parseFloat(clean) || 0;
        return sum + v;
      }, 0);
    },

    añadirFila() {
      this.filas.push({ valor: '' });
      this.$nextTick(() => {
        const inputs = this.$el.querySelectorAll('input[type="text"]');
        if (inputs.length > 0) inputs[inputs.length - 1].focus();
      });
    },

    quitarFila(idx) {
      if (this.filas.length > 1) {
        this.filas.splice(idx, 1);
        this.calcular();
      }
    },

    limpiar() {
      this.filas = [{ valor: '' }];
      this.resultado = 0;
    },

    fijarResultado() {
      if (!this.resultado) return;
      this.fijados.push(this.resultado);
    },

    quitarFijado(idx) {
      this.fijados.splice(idx, 1);
    },

    get totalFijados() {
      return this.fijados.reduce((s, v) => s + v, 0);
    },

    formatearNum(v) {
      return v.toLocaleString('es-ES', {
        minimumFractionDigits: 2,
        maximumFractionDigits: 2
      });
    },

    formatearResultado() {
      return this.formatearNum(this.resultado);
    }
  }));

  // --- Exportar Excel ---
  Alpine.data('exportarExcel', () => ({
    modulo: 'expedientes',
    columnas: [],
    filtros: {},
    fechaDesde: '',
    fechaHasta: '',
    cargando: false,

    init() {
      this.$watch('modulo', () => this.cargarColumnas());
      this._prevOpen = false;
      this.$watch('$store.modals.stack', () => {
        const open = Alpine.store('modals').tiene('export-modal');
        if (open && !this._prevOpen) this.cargarColumnas();
        this._prevOpen = open;
      });
    },

    async cargarColumnas() {
      this.cargando = true;
      const contCols = this.$el.querySelector('#exp-columnas');
      const contFiltros = this.$el.querySelector('#exp-filtros-dinamicos');
      if (!contCols) { this.cargando = false; return; }
      contCols.innerHTML = '<p class="text-gray-500 text-xs col-span-full">Cargando...</p>';
      if (contFiltros) contFiltros.innerHTML = '';

      try {
        const res = await fetch('/api/columnas-modulo?modulo=' + encodeURIComponent(this.modulo));
        if (!res.ok) { contCols.innerHTML = '<p class="text-red-400 text-xs col-span-full">Error al cargar</p>'; return; }
        const data = await res.json();

        this.columnas = (data.view_cols || []).map(c => ({ nombre: c, seleccionada: true }));

        contCols.innerHTML = '';
        this.columnas.forEach(c => {
          const lbl = document.createElement('label');
          lbl.className = 'exp-checkbox-label flex items-center gap-2 text-sm cursor-pointer';
          const cb = document.createElement('input');
          cb.type = 'checkbox';
          cb.className = 'exp-col';
          cb.checked = c.seleccionada;
          cb.addEventListener('change', () => { c.seleccionada = cb.checked; });
          lbl.appendChild(cb);
          lbl.appendChild(document.createTextNode(' ' + c.nombre.replace(/_/g, ' ')));
          contCols.appendChild(lbl);
        });

        if (contFiltros) {
          contFiltros.innerHTML = '';
          const catalogFilters = window.PAGE_DATA?.CatalogFilters || {};
          const catalogs = await window.obtenerCatalogos();
          (data.table_cols || []).forEach(col => {
            const catInfo = catalogFilters[col];
            if (catInfo && catalogs[catInfo.key]) {
                const items = catalogs[catInfo.key].filter(i => !i.modulo || i.modulo === 'global' || i.modulo === this.modulo);
              if (items.length > 0) {
                const div = document.createElement('div');
                div.className = 'flex flex-col';
                const label = document.createElement('label');
                label.className = 'label';
                label.textContent = catInfo.label;
                div.appendChild(label);
                const select = document.createElement('select');
                select.className = 'input exp-filter-input';
                select.name = col;
                const optAll = document.createElement('option');
                optAll.value = '';
                optAll.textContent = 'Todos';
                select.appendChild(optAll);
                items.forEach(i => {
                  const opt = document.createElement('option');
                  opt.value = String(i.id);
                  if (i.id_gerencia) opt.dataset.idGerencia = String(i.id_gerencia);
                  opt.textContent = i.nombre;
                  select.appendChild(opt);
                });
                select.addEventListener('change', () => { this.filtros[col] = select.value; });
                div.appendChild(select);
                contFiltros.appendChild(div);
              }
            }
          });
        }
      } catch(e) {
        contCols.innerHTML = '<p class="text-red-400 text-xs col-span-full">Error de conexión</p>';
      } finally {
        this.cargando = false;
      }
    },

    validarFechas() {
      const esCompleta = (v) => typeof v === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(v) && Number(v.slice(0, 4)) >= 1900;
      // Las fechas en conflicto se señalan sin borrar el valor: se corrige la
      // fecha o se exporta sin rango.
      if (esCompleta(this.fechaDesde) && esCompleta(this.fechaHasta) && this.fechaDesde > this.fechaHasta) {
        Alpine.store('toast').mostrar('La fecha desde no puede ser mayor que la fecha hasta', 'error');
      }
    },

    exportar() {
      const esCompleta = (v) => typeof v === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(v) && Number(v.slice(0, 4)) >= 1900;
      if (esCompleta(this.fechaDesde) && esCompleta(this.fechaHasta) && this.fechaDesde > this.fechaHasta) {
        Alpine.store('toast').mostrar('La fecha desde no puede ser mayor que la fecha hasta', 'error');
        this.cargando = false;
        return;
      }
      if ((this.fechaDesde && !esCompleta(this.fechaDesde)) || (this.fechaHasta && !esCompleta(this.fechaHasta))) {
        Alpine.store('toast').mostrar('Fecha de creación incompleta; revisa el año (quedó parcial al escribirla)', 'error');
        this.cargando = false;
        return;
      }
      const columnas = this.columnas.filter(c => c.seleccionada).map(c => c.nombre);
      if (!columnas.length) {
        Alpine.store('toast').warning('Selecciona al menos una columna para exportar.');
        return;
      }
      const data = {
        modulo: this.modulo,
        fecha_desde: this.fechaDesde,
        fecha_hasta: this.fechaHasta,
        columnas: columnas.join(','),
        ...this.filtros
      };
      const params = new URLSearchParams();
      Object.entries(data).forEach(([name, value]) => {
        if (value !== '' && value != null) params.append(name, value);
      });
      this.cargando = true;
      fetch('/api/exportar-excel?' + params.toString())
        .then(async res => {
          if (!res.ok) {
            let msg = 'No se pudo exportar.';
            try { const j = await res.json(); if (j && j.error) msg = j.error; } catch (_) {}
            throw new Error(msg);
          }
          const blob = await res.blob();
          let nombre = 'exportacion.xlsx';
          const cd = res.headers.get('Content-Disposition') || '';
          const match = cd.match(/filename="?([^";]+)"?/i);
          if (match) nombre = match[1];
          const url = URL.createObjectURL(blob);
          const a = document.createElement('a');
          a.href = url; a.download = nombre;
          document.body.appendChild(a); a.click(); a.remove();
          setTimeout(() => URL.revokeObjectURL(url), 1000);
          Alpine.store('toast').success('Exportación completada.');
        })
        .catch(err => Alpine.store('toast').error(err.message || 'No se pudo exportar.'))
        .finally(() => { this.cargando = false; });
    }
  }));

  // --- Filtro Superintendencias ---
  Alpine.data('filtroSuperintendencias', (supOpts) => ({
    superintendencias: supOpts || [],
    gerenciasPermitidas: [],

    init() {
      const gerenciaSelect = this.$el.querySelector('#f-id_gerencia');
      this.gerenciasPermitidas = Array.from(gerenciaSelect?.options || [])
        .map(option => String(option.value || ''))
        .filter(Boolean);
    },

    get superintendenciasFiltradas() {
      const gerencia = String(this.registro?.id_gerencia ?? '');
      if (!gerencia) return [];
      const permitidas = new Set(this.gerenciasPermitidas);
      return this.superintendencias.filter(s =>
        permitidas.has(String(s.id_gerencia)) && String(s.id_gerencia) === gerencia
      );
    },

    sincronizarSuperintendencia(select) {
      const value = String(this.registro?.id_superintendencia ?? '');
      const existe = !value || this.superintendenciasFiltradas.some(s => String(s.id) === value);
      if (!existe) this.registro.id_superintendencia = '';

      this.$nextTick(() => {
        const actual = String(this.registro?.id_superintendencia ?? '');
        const disponible = Array.from(select.options).some(option => option.value === actual);
        select.value = disponible ? actual : '';
      });
    }
  }));

  // --- Formulario Módulo (conversión USD/Bs) ---
  const MAX_RECOBRO_PERIODOS = 10;
  const CAMPOS_CLAVE_EXPEDIENTE = [
    { columna: 'solped', etiqueta: 'SOLPED' },
    { columna: 'nro_proceso', etiqueta: 'N° de Proceso' },
    { columna: 'nro_contrato_sicac', etiqueta: 'N° SICAC' },
    { columna: 'nro_contrato_sap', etiqueta: 'N° SAP' }
  ];
  Alpine.data('formularioModulo', (modulo, registroInicial) => ({
    modulo: modulo || 'expedientes',
    registro: registroInicial || {},
    documentosSeleccionados: [],
    documentosLibres: [],
    documentoLibre: '',
    autoObs: '',
    autoHistorial: '',
    _obsReady: false,
    _pendingObs: {},
    ordenExcel: true,
    modoDias: 'calendario',
    _diasAutoHasta: false,
    _diasAutoDias: false,
    _ultimaHastaAuto: '',
    _ultimaDiasAuto: '',
    _fieldStructure: null,
    _reordenAplicado: 0,
    _historyReady: false,
    _historyCtx: null,
    _onHistoryApply: null,
    _historyTimer: null,
    _historyApplying: false,
    _initialSnapshot: '',
    frentesAdicionales: [],
    frentesEnNumeros: false,
    _cantidadFrentesAplicada: 0,
    _ajustandoFrentes: false,
    fechasAdicionales: [],
    cantidadFechas: '1',
    _cantidadFechasAplicada: 0,
    _periodosInvalidos: '',
    duplicadoInstantaneo: null,
    _duplicadoTimer: null,
    _duplicadoBusqueda: 0,

    init() {
      this._normalizarEnteros();
      if (this.modulo === 'expedientes') this._inicializarFrentes();
      if (this.modulo === 'recobros') {
        this._inicializarFechasAdicionales();
        if (this._periodosInvalidos) {
          this.$nextTick(() => Alpine.store('toast').error(this._periodosInvalidos));
        }
      }
      this._onHistoryApply = (event) => {
        const s = event.detail;
        if (!s || s.registro == null || s._formularioHistoryApplied) return;
        this._applyHistoryState(s, false);
      };
      window.addEventListener('baseaccess-history-apply', this._onHistoryApply);
      this.documentosSeleccionados = Array.isArray(this.registro.documentos) ? this.registro.documentos.map(d => ({ id: Number(d.id), nombre: d.nombre })) : [];
      this.documentosLibres = [...new Set(String(this.registro.documentos_texto || '').split(' / ').map(s => s.trim()).filter(Boolean))];
      if (!this.registro.id_estatus) this.registro.id_estatus = '1';
      const obs = String(this.registro.observaciones || '');
      const sepIdx = obs.indexOf('\n---\n');
      if (sepIdx >= 0) {
        this.autoHistorial = obs.slice(0, sepIdx);
        this.registro.observaciones = obs.slice(sepIdx + 5);
      }
      this._trackInicial = {
        documentos: this.documentosSeleccionados.map(d => d.id).sort().join(','),
        documentosLibres: [...this.documentosLibres].sort().join('\u001f'),
        fecha_recibido: this.registro.fecha_recibido,
        fecha_devuelto: this.registro.fecha_devuelto,
        id_estatus: this.registro.id_estatus
      };
      // Habilitar las observaciones automáticas en tiempo real: el estado
      // inicial ya quedó capturado, así los $watch registrados a continuación
      // pueden actualizar autoObs al instante (antes _obsReady quedaba en
      // false para siempre y _obsCambio no hacía nada).
      this._obsReady = true;
      if (!this.registro.modulo) this.registro.modulo = this.modulo;
      this._initialSnapshot = this._formSnapshot();
      this._historyCtx = { kind: 'form', modulo: this.modulo, id: this.registro[this._idColumna()] || 'new' };
      this._historyReady = true;
      this._pushHistory(true);
      this.$watch('documentosSeleccionados', () => {
         this._obsDocumentos();
       }, { deep: true });
      this.$watch('documentosLibres', () => {
        this._obsDocumentos();
      }, { deep: true });
      this.$watch('registro.fecha_recibido', (v, old) => {
        if (!this._historyApplying) this._obsCambio('Fecha Recibido', 'fecha_recibido', old, v);
      });
      this.$watch('registro.fecha_devuelto', (v, old) => {
        if (!this._historyApplying) this._obsCambio('Fecha Devuelto', 'fecha_devuelto', old, v);
      });
      this.$watch('registro.id_estatus', (v, old) => {
        if (!this._historyApplying) this._obsCambio('Estatus', 'id_estatus', old, v);
      });
      this.$watch('registro', () => {
        if (!this._historyApplying) this._pushHistory();
      }, { deep: true });
      this.$watch('documentosSeleccionados', () => {
        if (!this._historyApplying) this._pushHistory();
      }, { deep: true });
      if (this.modulo === 'expedientes') {
        this.$watch('registro.cantidad_frentes', value => this._cambiarCantidadFrentes(value));
        this.$watch('frentesAdicionales', () => {
          if (!this._historyApplying) this._pushHistory();
        }, { deep: true });
        CAMPOS_CLAVE_EXPEDIENTE.forEach(campo => {
          this.$watch('registro.' + campo.columna, value => this._buscarDuplicadoInstantaneo(campo, value));
        });
      }
      if (this.modulo === 'recobros') {
        this.$watch('fechasAdicionales', () => {
          if (!this._historyApplying) this._pushHistory();
        }, { deep: true });
      }
      if (this.modulo === 'vacaciones') {
        this.$watch('registro.cantidad_dias', v => {
          if (this._diasAutoDias && v !== this._ultimaDiasAuto) this._diasAutoDias = false;
          this.calcularDiasVacaciones();
        });
        this.$watch('registro.fecha_desde', () => this.calcularDiasVacaciones());
        this.$watch('registro.fecha_hasta', v => {
          if (this._diasAutoHasta && v !== this._ultimaHastaAuto) this._diasAutoHasta = false;
          this.calcularDiasVacaciones();
        });
        this.$watch('modoDias', () => this.calcularDiasVacaciones());
      }
      this.$nextTick(() => {
        if (this.modulo === 'expedientes') this._actualizarInputsFrentes();
        // El reordenamiento se difiere FUERA del ciclo de inicialización de
        // Alpine: mover nodos con appendChild durante el init puede chocar
        // con el MutationObserver de Alpine y dejar el formulario en blanco
        // de forma intermitente (se arreglaba reabriendo el formulario).
        window.setTimeout(() => this._reordenar(), 0);
      });
    },

    _normalizarEnteros() {
      const enteros = ['anio', 'cantidad_dias', 'dias_periodo', 'cantidad_frentes'];
      enteros.forEach(key => {
        const val = this.registro[key];
        if (typeof val !== 'string' || !val) return;
        if (!/[.,]/.test(val)) return;
        const limpio = val.replace(/[^0-9-]/g, '');
        if (limpio !== val) this.registro[key] = limpio;
      });
    },

    _formSnapshot() {
      const registro = Object.fromEntries(Object.entries(this.registro).map(([key, value]) => [
        key,
        key.startsWith('id_') && value !== null && value !== '' ? String(value) : value
      ]));
      const documentos = [...new Set(this.documentosSeleccionados.map(documento =>
        documento.id === null || documento.id === '' ? documento.id : String(documento.id)
      ))].sort();
      const frentesAdicionales = this.modulo === 'expedientes' ? this._frentesSnapshot() : [];
      const fechasAdicionales = this.modulo === 'recobros' ? this.fechasAdicionales : [];
      return JSON.stringify({ registro, documentos, documentosLibres: this.documentosLibres, autoObs: this.autoObs, autoHistorial: this.autoHistorial, pendingObs: this._pendingObs, frentesAdicionales, fechasAdicionales });
    },
    tieneCambios() { return this._initialSnapshot !== this._formSnapshot(); },
    abrirGestionCatalogos() { window.abrirGestionCatalogos?.(this.modulo); },

    destroy() {
      if (this._onHistoryApply) window.removeEventListener('baseaccess-history-apply', this._onHistoryApply);
      if (this._historyTimer !== null) clearTimeout(this._historyTimer);
      if (this._duplicadoTimer !== null) clearTimeout(this._duplicadoTimer);
      if (this._historyCtx) Alpine.store('history').clear(this._historyCtx);
    },

    _buscarDuplicadoInstantaneo(campo, valor) {
      if (this.modulo !== 'expedientes') return;
      if (this._duplicadoTimer !== null) clearTimeout(this._duplicadoTimer);
      this.duplicadoInstantaneo = null;
      const texto = String(valor ?? '').trim();
      const busqueda = ++this._duplicadoBusqueda;
      if (!texto) return;

      this._duplicadoTimer = window.setTimeout(async () => {
        const params = new URLSearchParams({
          modulo: this.modulo,
          campo: campo.columna,
          valor: texto,
          id: String(this.registro[this._idColumna()] || '')
        });
        try {
          const response = await fetch('/api/buscar-duplicado?' + params.toString());
          const data = await response.json();
          if (busqueda !== this._duplicadoBusqueda || !response.ok) return;
          this.duplicadoInstantaneo = data.duplicado || null;
        } catch (_) {
          // La validación al guardar sigue siendo la última garantía si la
          // consulta instantánea no está disponible temporalmente.
        }
      }, 350);
    },

    _idColumna() {
      const map = {
        expedientes: 'id_expediente', requisiciones: 'id_requisicion', memorandums: 'id_memorandum',
        recobros: 'id_recobro', valuaciones: 'id_valuacion', aprobacion_jd: 'id_aprobacion_jd',
        certificacion_bdu: 'id_certificacion_bdu', vacaciones: 'id_vacacion', reposos_medicos: 'id_reposo_medico'
      };
      return map[this.modulo] || 'id_expediente';
    },

    _pushHistory(immediate = false) {
      if (!this._historyReady || this._historyApplying) return;
      if (this._historyTimer !== null) clearTimeout(this._historyTimer);
      this._historyTimer = null;
      if (immediate) this._saveHistorySnapshot();
      else this._historyTimer = setTimeout(() => this._saveHistorySnapshot(), 250);
    },

    _saveHistorySnapshot() {
      this._historyTimer = null;
      if (!this._historyReady || this._historyApplying) return;
      const state = JSON.parse(JSON.stringify({
        registro: this.registro,
        documentosSeleccionados: this.documentosSeleccionados,
        documentosLibres: this.documentosLibres,
        autoObs: this.autoObs,
        autoHistorial: this.autoHistorial,
        _pendingObs: this._pendingObs,
        frentesAdicionales: this.modulo === 'expedientes' ? this._frentesSnapshot() : [],
        fechasAdicionales: this.modulo === 'recobros' ? this.fechasAdicionales : []
      }));
      Alpine.store('history').snapshot(this._historyCtx, state);
    },

    _flushPendingHistory() {
      if (this._historyTimer !== null) clearTimeout(this._historyTimer);
      this._historyTimer = null;
      this._saveHistorySnapshot();
    },

    _applyHistoryState(state, notify = true) {
      if (!state) return false;
      if (this._historyTimer !== null) clearTimeout(this._historyTimer);
      this._historyTimer = null;
      this._historyApplying = true;
      const restored = JSON.parse(JSON.stringify(state));
      this.registro = restored.registro || {};
      this.documentosSeleccionados = restored.documentosSeleccionados || [];
      this.documentosLibres = Array.isArray(restored.documentosLibres)
        ? restored.documentosLibres.map(s => String(s))
        : [...new Set(String(this.registro.documentos_texto || '').split(' / ').map(s => s.trim()).filter(Boolean))];
      this.autoObs = restored.autoObs || '';
      this.autoHistorial = restored.autoHistorial || '';
      this._pendingObs = restored._pendingObs || {};
      if (this.modulo === 'expedientes') {
        const frentes = Array.isArray(restored.frentesAdicionales)
          ? restored.frentesAdicionales
          : restored.registro?.frentes_adicionales;
        this.frentesAdicionales = this._normalizarFrentes(frentes);
        this._ajustarFrentesLocales(this._cantidadFrentes());
        this._cantidadFrentesAplicada = this._cantidadFrentes();
      }
      if (this.modulo === 'recobros') {
        this.fechasAdicionales = Array.isArray(restored.fechasAdicionales)
          ? this._normalizarFechasAdicionales(restored.fechasAdicionales)
          : this._construirFechasDesdeRegistro(restored.registro);
        if (this.fechasAdicionales.length <= MAX_RECOBRO_PERIODOS) this._periodosInvalidos = '';
        this.cantidadFechas = String(this.fechasAdicionales.length);
        this._cantidadFechasAplicada = this.fechasAdicionales.length;
        this.sincronizarFechas();
      }
      this.$nextTick(() => {
        window.dispatchEvent(new CustomEvent('baseaccess-currency-sync', {
          detail: { registro: restored.registro || {} }
        }));
        if (this.modulo === 'expedientes') this._actualizarInputsFrentes();
        this._historyApplying = false;
      });
      if (notify) {
        window.dispatchEvent(new CustomEvent('baseaccess-history-apply', {
          detail: { ...restored, _formularioHistoryApplied: true }
        }));
      }
      return true;
    },

    undoCambio() {
      this._flushPendingHistory();
      const prev = Alpine.store('history').undo(this._historyCtx);
      return this._applyHistoryState(prev);
    },

    redoCambio() {
      this._flushPendingHistory();
      const next = Alpine.store('history').redo(this._historyCtx);
      return this._applyHistoryState(next);
    },

    _obsLineaCompleta() {
      const doc = this.textoDocumentos();
      const est = this._obsLabel('Estatus', String(this.registro.id_estatus || ''));
      const dev = this.registro.fecha_devuelto;
      const rec = this.registro.fecha_recibido;
      const parts = [];
      if (dev) parts.push(`Fecha Devuelto: ${dev}`);
      else if (rec) parts.push(`Fecha Recibido: ${rec}`);
      if (doc) parts.push(`Documento: ${doc}`);
      if (est) parts.push(`Estatus: ${est}`);
      return parts.length ? parts.join(', ') : '';
    },

    agregarDocumento(id) {
      const n = Number(id);
      if (!n || this.documentosSeleccionados.some(d => Number(d.id) === n)) return;
      const option = document.querySelector('[data-catalog-name="documento"] option[value="' + n + '"]');
      const item = option ? { id: n, nombre: option.textContent.trim(), modulo: option.dataset.modulo } : null;
      if (item && item.modulo && item.modulo !== 'global' && item.modulo !== this.modulo) return;
      if (item) { this.documentosSeleccionados.push({ id: item.id, nombre: item.nombre }); this._obsDocumentos(); this._pushHistory(); }
    },

    quitarDocumento(id) {
      this.documentosSeleccionados = this.documentosSeleccionados.filter(d => Number(d.id) !== Number(id));
      this._obsDocumentos();
      this._pushHistory();
    },

    _obsDocumentos() {
      if (this._historyApplying) return;
      const documentos = this.documentosSeleccionados.map(d => d.id).sort().join(',');
      const iniciales = this._trackInicial.documentos;
      const documentosLibres = [...this.documentosLibres].sort().join('\u001f');
      const libresIniciales = this._trackInicial.documentosLibres;
      if (documentos === iniciales && documentosLibres === libresIniciales) {
        delete this._pendingObs.Documento;
        this.autoObs = Object.keys(this._pendingObs).length ? this._obsLineaCompleta() : '';
        return;
      }
      this._pendingObs.Documento = true;
      this.autoObs = this._obsLineaCompleta();
    },

    agregarDocumentoLibre() {
      const txt = String(this.documentoLibre || '').trim();
      if (!txt) return;
      this.documentoLibre = '';
      if (this.documentosLibres.includes(txt)) return;
      this.documentosLibres.push(txt);
      this.autoObs = this._obsLineaCompleta();
      this._pushHistory();
    },

    quitarDocumentoLibre(txt) {
      this.documentosLibres = this.documentosLibres.filter(t => t !== txt);
      this.autoObs = this._obsLineaCompleta();
      this._pushHistory();
    },

    hayDocumentos() {
      return this.documentosSeleccionados.length > 0 || this.documentosLibres.length > 0;
    },

    textoDocumentos() {
      const nombres = this.documentosSeleccionados.map(d => d.nombre);
      return nombres.concat(this.documentosLibres).join(' / ');
    },

    toggleOrden() {
      this.ordenExcel = !this.ordenExcel;
      this.$nextTick(() => this._reordenar());
    },

    _reordenar() {
      // $el no sirve aquí: según desde dónde se invoque es el botón de toggle
      // o undefined (fuera del ciclo de evaluación de Alpine). La raíz del
      // formulario se resuelve por su id, único en la aplicación.
      const root = document.getElementById('form-expediente');
      if (!root || !root.isConnected) return;
      const container = root.querySelector('#excel-order-container');
      if (!container) {
        console.warn('[OrdenExcel] #excel-order-container no encontrado en el formulario');
        return;
      }
      const allFields = Array.from(root.querySelectorAll('[data-orden-excel]'));
      if (allFields.length === 0) {
        console.warn('[OrdenExcel] No hay campos con data-orden-excel');
        return;
      }

      if (this.ordenExcel) {
        if (!this._fieldStructure) {
          this._fieldStructure = allFields.map(el => ({ el, parent: el.parentNode }));
        }
        const fields = Array.from(root.querySelectorAll('[data-orden-excel]'));
        fields.sort((a, b) => parseInt(a.dataset.ordenExcel, 10) - parseInt(b.dataset.ordenExcel, 10));
        // Idempotente: si un campo ya está en el contenedor no se vuelve a
        // mover (evita conflictos con Alpine cuando el reorden se reaplica).
        fields.forEach(f => { if (!container.contains(f)) container.appendChild(f); });
        root.querySelectorAll('fieldset').forEach(fs => { fs.style.display = 'none'; });
        container.style.display = 'grid';
        this._sincronizarVisibilidadFrentes(root);
        // Auto-corrección: si Alpine aún estaba inicializando el árbol al
        // mover los campos, reaplicar el orden en el siguiente frame.
        if (this._reordenAplicado !== fields.length) {
          this._reordenAplicado = fields.length;
          const rootRef = root;
          window.setTimeout(() => {
            if (this.ordenExcel && rootRef.isConnected && rootRef.querySelector('#excel-order-container')) {
              this._reordenar();
            }
          }, 50);
        }
      } else {
        container.style.display = 'none';
        if (this._fieldStructure) {
          this._fieldStructure.forEach(item => {
            // Comparación exacta de padre: contains() no sirve aquí porque
            // los campos hijos directos de modal-body siguen "contenidos" por
            // él aun después de moverse al contenedor Excel (que también
            // desciende de modal-body) y quedaban atrapados, ocultos, dentro.
            if (item.parent && item.parent.isConnected && item.el.parentNode !== item.parent) {
              item.parent.appendChild(item.el);
            }
          });
        }
        root.querySelectorAll('fieldset').forEach(fs => { fs.style.display = ''; });
        this._sincronizarVisibilidadFrentes(root);
        this._reordenAplicado = 0;
      }
    },

    _sincronizarVisibilidadFrentes(root) {
      if (this.modulo !== 'expedientes') return;
      const usaFrentes = this._cantidadFrentes() > 1;
      // Orden Excel mueve estos nodos fuera de su ubicación original. Al
      // moverlos, Alpine puede perder el display aplicado por x-show; se
      // sincronizan ambos lados para no mostrar campos base y frentes a la
      // vez, ni dejar visible el bloque cuando solo hay un frente.
      root.querySelectorAll('[x-show]').forEach(element => {
        const expresion = (element.getAttribute('x-show') || '').replace(/\s+/g, '');
        if (expresion === 'mostrarFrentesAdicionales()') {
          element.style.display = usaFrentes ? '' : 'none';
        } else if (expresion === '!mostrarFrentesAdicionales()') {
          element.style.display = usaFrentes ? 'none' : '';
        }
      });
    },

    _obsCambio(label, key, oldVal, newVal) {
      if (!this._obsReady || this._historyApplying) return;
      const old = String(oldVal || '').trim();
      const nw = String(newVal || '').trim();
      if (old === nw) return;
      if (nw === String(this._trackInicial[key] || '').trim()) {
        delete this._pendingObs[label];
      } else {
        this._pendingObs[label] = true;
      }
      this.autoObs = this._obsLineaCompleta();
    },

    _obsLabel(label, val) {
      if (!val) return '(vacío)';
      if (label === 'Documento') {
        const option = document.querySelector('[data-catalog-name="documento"] option[value="' + val + '"]');
        if (option) return option.textContent.trim();
      }
      if (label === 'Estatus') {
        const option = document.querySelector('#f-id_estatus option[value="' + val + '"]');
        if (option) return option.textContent.trim();
      }
      return val;
    },

    prepararObservaciones() {
      const manual = String(this.registro.observaciones || '').trim();
      const auto = this.autoObs;
      const combinado = auto ? (manual ? auto + '\n---\n' + manual : auto) : manual;
      this.registro.observaciones = combinado;
      const el = document.getElementById('f-observaciones');
      if (el) el.value = combinado;
      this._pendingObs = {};
      this.autoHistorial = this.autoObs;
      this.autoObs = '';
    },

    _inicializarFrentes() {
      const cantidad = this._cantidadFrentes();
      if (cantidad <= 1) {
        // Con 1 frente (o menos) no hay frentes adicionales: se evita
        // reconstruir frentes fantasma aunque la BD tenga filas heredadas.
        this.frentesAdicionales = [];
        this._cantidadFrentesAplicada = cantidad;
        return;
      }
      this.frentesAdicionales = this._normalizarFrentes(this.registro.frentes_adicionales);
      this._ajustarFrentesLocales(cantidad);
      this._cantidadFrentesAplicada = cantidad;
    },

    _normalizarFrentes(frentes) {
      if (!Array.isArray(frentes)) return [];
      const porOrden = new Map();
      frentes.forEach((frente, index) => {
        const orden = Number(frente?.orden);
        // Un orden < 2 es el "Frente 1" (datos base) duplicado dentro de los
        // adicionales: se descarta en vez de remapearlo a un frente extra.
        if (Number.isInteger(orden) && orden < 2) return;
        const normalizado = Number.isInteger(orden) && orden >= 2 ? orden : index + 2;
        if (!porOrden.has(normalizado)) {
          porOrden.set(normalizado, {
            orden: normalizado,
            id_empresa: frente?.id_empresa == null ? '' : String(frente.id_empresa),
            monto_adjudicado_bs: frente?.monto_adjudicado_bs == null ? '' : String(frente.monto_adjudicado_bs),
            monto_adjudicado_usd: frente?.monto_adjudicado_usd == null ? '' : String(frente.monto_adjudicado_usd)
          });
        }
      });
      return Array.from(porOrden.values()).sort((a, b) => a.orden - b.orden);
    },

    // --- Recobros: periodos de ejecución (estilo cantidad de frentes) ---
    _normalizarFechasAdicionales(raw) {
      let fechas = [];
      try {
        const parsed = (typeof raw === 'string' && raw.trim()) ? JSON.parse(raw) : (Array.isArray(raw) ? raw : []);
        if (Array.isArray(parsed)) fechas = parsed;
      } catch (e) { fechas = []; }
      return fechas.map(f => ({
        fecha_inicio: f?.fecha_inicio || '',
        fecha_final: f?.fecha_final || ''
      }));
    },

    _construirFechasDesdeRegistro(reg) {
      const extras = this._normalizarFechasAdicionales(reg?.fechas_adicionales);
      const fechas = [
        { fecha_inicio: reg?.fecha_inicio || '', fecha_final: reg?.fecha_final || '' },
        ...extras
      ];
      if (fechas.length > MAX_RECOBRO_PERIODOS) {
        this._periodosInvalidos = 'El registro heredó ' + fechas.length + ' períodos; el máximo es ' + MAX_RECOBRO_PERIODOS + '. Reduce la cantidad antes de guardar.';
      } else {
        this._periodosInvalidos = '';
      }
      return fechas;
    },

    _inicializarFechasAdicionales() {
      this.fechasAdicionales = this._construirFechasDesdeRegistro(this.registro);
      this.cantidadFechas = String(this.fechasAdicionales.length);
      this._cantidadFechasAplicada = this.fechasAdicionales.length;
    },

    spinFechas(delta) {
      if (this.modulo !== 'recobros') return;
      const actual = Number.parseInt(this.cantidadFechas, 10) || 1;
      const nuevo = Math.max(1, Math.min(MAX_RECOBRO_PERIODOS, actual + delta));
      this.cantidadFechas = String(nuevo);
      this._cambiarCantidadFechas();
    },

    async _cambiarCantidadFechas() {
      if (this.modulo !== 'recobros' || this._historyApplying) return;
      const nueva = Math.max(1, Math.min(MAX_RECOBRO_PERIODOS, Number.parseInt(this.cantidadFechas, 10) || 1));
      if (nueva === this._cantidadFechasAplicada) return;
      const anterior = this._cantidadFechasAplicada;
      const sobrantes = nueva < anterior ? this.fechasAdicionales.slice(nueva) : [];
      if (sobrantes.some(f => (f.fecha_inicio || f.fecha_final))) {
        const aceptado = await AppUI.confirm({
          title: 'Reducir cantidad de fechas',
          message: 'Se eliminarán las fechas de los periodos que queden fuera de la nueva cantidad. ¿Deseas continuar?',
          cancelLabel: 'Conservar datos',
          confirmLabel: 'Eliminar sobrantes',
          tone: 'warning'
        });
        if (!aceptado) {
          this.cantidadFechas = String(anterior);
          return;
        }
      }
      this._cantidadFechasAplicada = nueva;
      while (this.fechasAdicionales.length < nueva) this.fechasAdicionales.push({ fecha_inicio: '', fecha_final: '' });
      if (this.fechasAdicionales.length > nueva) this.fechasAdicionales = this.fechasAdicionales.slice(0, nueva);
      this._periodosInvalidos = '';
      this.sincronizarFechas();
    },

    sincronizarFechas() {
      if (this.modulo !== 'recobros') return;
      const base = this.fechasAdicionales[0];
      if (base) {
        this.registro.fecha_inicio = base.fecha_inicio || '';
        this.registro.fecha_final = base.fecha_final || '';
      }
      this.registro.fechas_adicionales = JSON.stringify(
        this.fechasAdicionales.slice(1).map(f => ({
          fecha_inicio: f.fecha_inicio || '',
          fecha_final: f.fecha_final || ''
        }))
      );
    },

    _frenteVacio(orden) {
      return { orden, id_empresa: '', monto_adjudicado_bs: '', monto_adjudicado_usd: '' };
    },

    _cantidadFrentes() {
      const valor = Number.parseInt(String(this.registro.cantidad_frentes ?? ''), 10);
      return Number.isFinite(valor) ? Math.max(0, valor) : 0;
    },

    _ajustarFrentesLocales(cantidad) {
      const cantidadNum = Number(cantidad);
      if (!Number.isFinite(cantidadNum) || cantidadNum <= 1) {
        // Con 1 frente (o menos) el array de frentes adicionales SIEMPRE
        // queda vacío: nunca se conserva un frente extra en ese estado.
        this.frentesAdicionales = [];
        return;
      }
      const cantidadExtras = Math.max(0, cantidadNum - 1);
      const porOrden = new Map(this.frentesAdicionales.map(frente => [Number(frente.orden), frente]));
      this.frentesAdicionales = Array.from({ length: cantidadExtras }, (_, index) => {
        const orden = index + 2;
        return porOrden.get(orden) || this._frenteVacio(orden);
      });
    },

    _tieneDatosFrente(frente) {
      return ['id_empresa', 'monto_adjudicado_bs', 'monto_adjudicado_usd']
        .some(campo => String(frente?.[campo] ?? '').trim() !== '');
    },

    mostrarFrentesAdicionales() {
      return this.modulo === 'expedientes' && this._cantidadFrentes() > 1;
    },

    letraFrente(orden) {
      let valor = Math.max(1, Number.parseInt(orden, 10) || 1);
      let letra = '';
      while (valor > 0) {
        letra = String.fromCharCode(65 + ((valor - 1) % 26)) + letra;
        valor = Math.floor((valor - 1) / 26);
      }
      return letra;
    },

    nombreFrente(orden) {
      return (this.frentesEnNumeros ? 'Frente ' + orden : 'Frente ' + this.letraFrente(orden));
    },

    async _cambiarCantidadFrentes() {
      if (this.modulo !== 'expedientes' || this._ajustandoFrentes || this._historyApplying) return;
      const anterior = this._cantidadFrentesAplicada;
      const nuevaCantidad = this._cantidadFrentes();
      if (nuevaCantidad === anterior) return;

      const cantidadExtras = Math.max(0, nuevaCantidad - 1);
      const sobrantes = nuevaCantidad < anterior ? this.frentesAdicionales.slice(cantidadExtras) : [];
      if (sobrantes.some(frente => this._tieneDatosFrente(frente))) {
        const aceptado = await AppUI.confirm({
          title: 'Reducir cantidad de frentes',
          message: 'Se eliminarán los datos de los frentes que queden fuera de la nueva cantidad. ¿Deseas continuar?',
          cancelLabel: 'Conservar datos',
          confirmLabel: 'Eliminar sobrantes',
          tone: 'warning'
        });
        if (!aceptado) {
          this._ajustandoFrentes = true;
          this.registro.cantidad_frentes = String(anterior);
          this._ajustandoFrentes = false;
          // El array no se tocó (revertir cantidad_frentes lo mantiene
          // coherente), pero el hidden JSON debe quedar al día por si
          // después se guarda sin volver a cambiar la cantidad.
          this.serializarFrentesAdicionales();
          return;
        }
      }

      // Re-leer la cantidad después del diálogo: si cambió mientras estaba
      // abierto, el ajuste debe reflejar el valor FINAL del campo y nunca un
      // valor capturado antes del await (dejaba el estado inconsistente).
      const cantidadFinal = this._cantidadFrentes();
      this._ajustarFrentesLocales(cantidadFinal);
      this._cantidadFrentesAplicada = cantidadFinal;
      this.serializarFrentesAdicionales();
      this.$nextTick(() => {
        this._actualizarInputsFrentes();
        this._reordenar();
      });
    },

    _frentesSnapshot() {
      if (this.modulo !== 'expedientes') return [];
      return this.frentesAdicionales
        .filter(frente => (Number(frente.orden) || 0) >= 2)
        .map((frente, index) => ({
          orden: Number(frente.orden) || index + 2,
          id_empresa: this._numeroFrente(frente.id_empresa, true),
          monto_adjudicado_bs: this._numeroFrente(frente.monto_adjudicado_bs),
          monto_adjudicado_usd: this._numeroFrente(frente.monto_adjudicado_usd)
        }));
    },

    _numeroFrente(valor, entero = false) {
      if (valor == null || String(valor).trim() === '') return null;
      const numero = entero ? Number(valor) : this._parseValue(valor);
      if (!isFinite(numero)) return null;
      if (entero && (!Number.isInteger(numero) || numero <= 0)) return null;
      return entero ? numero : Math.round(numero * 100) / 100;
    },

    serializarFrentesAdicionales() {
      if (this.modulo !== 'expedientes') return '';
      const json = JSON.stringify(this._frentesSnapshot());
      const hidden = this.$el.querySelector('#f-frentes_adicionales_json');
      if (hidden && hidden.value !== json) hidden.value = json;
      return json;
    },

    _actualizarInputsFrentes() {
      if (this.modulo !== 'expedientes') return;
      this.frentesAdicionales.forEach(frente => {
        ['bs', 'usd'].forEach(moneda => {
          const campo = moneda === 'bs' ? 'monto_adjudicado_bs' : 'monto_adjudicado_usd';
          const id = 'f-frente-' + frente.orden + '-' + campo;
          const input = document.getElementById(id);
          if (!input) return;
          const raw = String(frente[campo] ?? '');
          input.dataset.raw = raw;
          if (!raw) {
            input.value = '';
            return;
          }
          const numero = this._parseValue(raw);
          input.value = isFinite(numero) ? numero.toLocaleString('es-ES', { minimumFractionDigits: 2, maximumFractionDigits: 2 }) : raw;
        });
      });
    },

    _normalizarMontoInput(valor) {
      let raw = String(valor ?? '').replace(/[^0-9.,-]/g, '');
      const negativo = raw.startsWith('-');
      raw = raw.replace(/-/g, '');
      const lastComma = raw.lastIndexOf(',');
      const lastDot = raw.lastIndexOf('.');
      let sep, intRaw, decRaw;
      if (lastComma > lastDot) { sep = ','; intRaw = raw.slice(0, lastComma); decRaw = raw.slice(lastComma + 1); }
      else if (lastDot > lastComma) { sep = '.'; intRaw = raw.slice(0, lastDot); decRaw = raw.slice(lastDot + 1); }
      else { sep = ''; intRaw = raw; decRaw = ''; }
      intRaw = intRaw.replace(/[.,-]/g, '').replace(/\D/g, '');
      decRaw = decRaw.replace(/\D/g, '').slice(0, 2);
      raw = sep ? intRaw + sep + decRaw : intRaw;
      if (!raw) return negativo ? '-' : raw;
      return (negativo ? '-' : '') + raw;
    },

    onMontoInput(event, origen, fieldName) {
      const input = event.target;
      let raw = input.value;
      raw = raw.replace(/[^0-9.,-]/g, '');
      const negativo = raw.startsWith('-');
      raw = raw.replace(/-/g, '');
      const lastComma = raw.lastIndexOf(',');
      const lastDot = raw.lastIndexOf('.');
      let sep, intRaw, decRaw;
      if (lastComma > lastDot) { sep = ','; intRaw = raw.slice(0, lastComma); decRaw = raw.slice(lastComma + 1); }
      else if (lastDot > lastComma) { sep = '.'; intRaw = raw.slice(0, lastDot); decRaw = raw.slice(lastDot + 1); }
      else { sep = ''; intRaw = raw; decRaw = ''; }
      intRaw = intRaw.replace(/[.,-]/g, '').replace(/\D/g, '');
      decRaw = decRaw.replace(/\D/g, '').slice(0, 2);
      raw = sep ? intRaw + sep + decRaw : intRaw;
      if (!raw && negativo) raw = '-';
      else if (raw) raw = (negativo ? '-' : '') + raw;
      input.value = raw;
      input.dataset.raw = raw;
      if (fieldName) this.registro[fieldName] = raw;
    },

    onFrenteMontoInput(frente, event, moneda) {
      if (this.modulo !== 'expedientes' || !frente) return;
      const input = event.target;
      const raw = this._normalizarMontoInput(input.value);
      input.value = raw;
      input.dataset.raw = raw;
      const origenKey = moneda === 'usd' ? 'monto_adjudicado_usd' : 'monto_adjudicado_bs';
      frente[origenKey] = raw;
    },

    onMontoBlur(event, key) {
      const raw = event.target.value;
      const num = this._parseValue(raw);
      if (!num) return;
      const formatted = num.toLocaleString('es-ES', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
      event.target.value = formatted;
      event.target.dataset.raw = raw;
      this.registro[key] = raw;
    },

    onMontoFocus(event) {
      if (event.target.dataset.raw !== undefined) {
        event.target.value = event.target.dataset.raw;
      }
    },

    calcularDiasVacaciones() {
      if (this._historyApplying) return;
      const desde = this._parseFecha(this.registro.fecha_desde);
      const hasta = this._parseFecha(this.registro.fecha_hasta);
      const dias = Math.round(Number(this.registro.cantidad_dias));
      const hayDias = isFinite(dias) && dias > 0;
      if (!desde) return;
      if (hayDias && (!hasta || this._diasAutoHasta)) {
        let d = new Date(desde);
        let n = Math.max(0, dias - 1);
        if (this.modoDias === 'habiles') {
          while (n > 0) {
            d.setDate(d.getDate() + 1);
            if (this._esHabil(d)) n -= 1;
          }
        } else {
          d.setDate(d.getDate() + n);
        }
        this._diasAutoHasta = true;
        this._diasAutoDias = false;
        const nuevaHasta = this._fmtFecha(d);
        this._ultimaHastaAuto = nuevaHasta;
        this.registro.fecha_hasta = nuevaHasta;
        return;
      }
      if (hasta && (!hayDias || this._diasAutoDias)) {
        if (hasta < desde) return;
        let total = 0;
        const d = new Date(desde);
        while (d <= hasta) {
          if (this.modoDias !== 'habiles' || this._esHabil(d)) total += 1;
          d.setDate(d.getDate() + 1);
        }
        this._diasAutoDias = true;
        this._diasAutoHasta = false;
        const nuevoDias = String(total);
        this._ultimaDiasAuto = nuevoDias;
        this.registro.cantidad_dias = nuevoDias;
        return;
      }
      this._diasAutoHasta = false;
      this._diasAutoDias = false;
    },

    _esHabil(d) {
      const day = d.getDay();
      return day !== 0 && day !== 6;
    },

    _fmtFecha(d) {
      if (!d) return '';
      const mm = String(d.getMonth() + 1).padStart(2, '0');
      const dd = String(d.getDate()).padStart(2, '0');
      return d.getFullYear() + '-' + mm + '-' + dd;
    },

    _parseFecha(v) {
      if (!v) return null;
      const s = String(v).trim();
      let m = s.match(/^(\d{4})-(\d{2})-(\d{2})$/);
      if (m) return new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]));
      m = s.match(/^(\d{2})\/(\d{2})\/(\d{4})$/);
      if (m) return new Date(Number(m[3]), Number(m[2]) - 1, Number(m[1]));
      return null;
    },

    fechaCompletaOpcional(v) {
      if (!v) return true;
      const m = String(v).match(/^(\d{4})-(\d{2})-(\d{2})$/);
      return !!m && Number(m[1]) >= 1900;
    },

    estatusClaseSelect(id) {
      const opcion = document.querySelector('#f-id_estatus option[value="' + String(id || '') + '"]');
      const catalogo = (window._catalogos?.estatus_detalle || []).find(item => String(item.id) === String(id || ''));
      const visualizacion = opcion?.dataset?.visualizacion || catalogo?.visualizacion || '';
      if (visualizacion === 'firmado') return 'estatus-firmado';
      if (visualizacion === 'pendiente') return 'estatus-pendiente';
      return 'estatus-otro';
    },

    validarFechas() {
      const pares = [
        ['fecha_recibido', 'fecha_devuelto', 'Recibido', 'Devuelto'],
        ['fecha_desde', 'fecha_hasta', 'Desde', 'Hasta'],
        ['fecha_inicio', 'fecha_final', 'Inicio', 'Final'],
        ['periodo_valuacion_desde', 'periodo_valuacion_hasta', 'Período Desde', 'Período Hasta']
      ];
      const esFechaCompleta = (v) => typeof v === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(v) && Number(v.slice(0, 4)) >= 1900;
      // Las fechas en conflicto se señalan sin borrar valores: el usuario las
      // corrige y el guardado las bloquea si siguen invertidas.
      pares.forEach(([desde, hasta, labelDesde, labelHasta]) => {
        const vDesde = this.registro[desde];
        const vHasta = this.registro[hasta];
        if (esFechaCompleta(vDesde) && esFechaCompleta(vHasta) && vDesde > vHasta) {
          Alpine.store('toast').mostrar(`La fecha ${labelDesde} no puede ser mayor que la fecha ${labelHasta}`, 'error');
        }
      });
      if (this.modulo === 'recobros') {
        this.fechasAdicionales.slice(1).forEach((f, indice) => {
          const vDesde = f.fecha_inicio;
          const vHasta = f.fecha_final;
          if (esFechaCompleta(vDesde) && esFechaCompleta(vHasta) && vDesde > vHasta) {
            Alpine.store('toast').mostrar(`En el periodo ${indice + 2} la fecha Inicio no puede ser mayor que la fecha Final`, 'error');
          }
        });
      }
    },

    validarAntesGuardar() {
      let ok = true;
      if (!this.registro.id_gerencia && this.registro.id_superintendencia) {
        this.registro.id_superintendencia = '';
        const superintendencia = document.getElementById('f-id_superintendencia');
        if (superintendencia) superintendencia.value = '';
        Alpine.store('toast').warning('Selecciona una gerencia antes de elegir una superintendencia.');
        ok = false;
      }
      const pares = [
        ['fecha_recibido', 'fecha_devuelto', 'Recibido', 'Devuelto'],
        ['fecha_desde', 'fecha_hasta', 'Desde', 'Hasta'],
        ['fecha_inicio', 'fecha_final', 'Inicio', 'Final'],
        ['periodo_valuacion_desde', 'periodo_valuacion_hasta', 'Período Desde', 'Período Hasta']
      ];
      const esFechaCompleta = (v) => typeof v === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(v) && Number(v.slice(0, 4)) >= 1900;
      pares.forEach(([desde, hasta, labelDesde, labelHasta]) => {
        const vDesde = this.registro[desde];
        const vHasta = this.registro[hasta];
        if (esFechaCompleta(vDesde) && esFechaCompleta(vHasta) && vDesde > vHasta) {
          Alpine.store('toast').mostrar(`La fecha ${labelDesde} no puede ser mayor que la fecha ${labelHasta}`, 'error');
          ok = false;
        }
      });
      if (this.modulo === 'recobros') {
        if (this._periodosInvalidos) {
          Alpine.store('toast').mostrar(this._periodosInvalidos, 'error');
          ok = false;
        }
        this.fechasAdicionales.slice(1).forEach((f, indice) => {
          const vDesde = f.fecha_inicio;
          const vHasta = f.fecha_final;
          if (esFechaCompleta(vDesde) && esFechaCompleta(vHasta) && vDesde > vHasta) {
            Alpine.store('toast').mostrar(`En el periodo ${indice + 2} la fecha Inicio no puede ser mayor que la fecha Final`, 'error');
            ok = false;
          }
        });
      }
      return ok;
    },

    appendDias() {
      const v = String(this.registro.tiempo_ejecucion || '').trim();
      if (v && !v.toUpperCase().endsWith('DÍAS') && !v.toUpperCase().endsWith('DIAS')) {
        const nuevo = v + ' DÍAS';
        this.registro.tiempo_ejecucion = nuevo;
        const el = document.getElementById('f-tiempo_ejecucion');
        if (el) el.value = nuevo;
      }
    },

    spinFrente(delta) {
      const actual = parseInt(this.registro.cantidad_frentes || '0', 10);
      const nuevo = Math.max(0, actual + delta);
      this.registro.cantidad_frentes = String(nuevo);
    },

    async duplicarRegistro(id) {
      if (!id) return;
      const confirmado = await AppUI.confirm({
        title: 'Duplicar registro',
        message: 'Se creará una copia de este registro con los mismos datos. ¿Deseas continuar?',
        cancelLabel: 'Cancelar',
        confirmLabel: 'Duplicar',
        tone: 'warning'
      });
      if (!confirmado) return;
      const url = '/api/duplicar-expediente?modulo=' + encodeURIComponent(this.modulo || 'expedientes');
      let response;
      try {
        response = await fetch(url, {
          method: 'POST',
          headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
          body: new URLSearchParams({ id: String(id) })
        });
      } catch (_) {
        AppUI.error('No se pudo duplicar el registro.');
        return;
      }
      let json = {};
      try { json = await response.json(); } catch (_) {}
      if (!response.ok || !json.success) {
        AppUI.error(json.error || 'No se pudo duplicar el registro.');
        return;
      }
      window.Alpine?.store('toast')?.success(json.message || 'Registro duplicado');
      window.refrescarTabla();
      await window.abrirFormularioEdicion(this.modulo, json.id);
    },

    _parseValue(v) {
      if (!v) return 0;
      v = String(v).trim();
      const negativo = v.startsWith('-');
      if (negativo) v = v.slice(1);
      const hasComma = v.includes(',');
      const hasDot = v.includes('.');
      if (hasComma && hasDot) {
        const lastComma = v.lastIndexOf(',');
        const lastDot = v.lastIndexOf('.');
        if (lastComma > lastDot) {
          v = v.replace(/\./g, '').replace(',', '.');
        } else {
          v = v.replace(/,/g, '').replace(/\.(?=.*\.)/, '');
        }
      } else if (hasComma && !hasDot) {
        v = v.replace(',', '.');
      } else if (!hasComma && hasDot) {
        if ((v.match(/\./g) || []).length > 1) {
          const lastDot = v.lastIndexOf('.');
          v = v.slice(0, lastDot).replace(/\./g, '') + v.slice(lastDot);
        }
      }
      v = v.replace(/[^0-9.]/g, '');
      const n = parseFloat(v);
      if (isNaN(n)) return 0;
      return negativo ? -n : n;
    }
  }));

  window.cerrarFormularioSeguro = async function () {
    const formElement = document.querySelector('#form-expediente [x-data]');
    const form = window.Alpine?.$data?.(formElement) || formElement?._x_dataStack?.[0];
    if (form?.tieneCambios?.()) {
      if (!await AppUI.confirm({
        title: 'Cambios sin guardar',
        message: 'Tienes cambios sin guardar. ¿Estás seguro de que deseas descartarlos?',
        cancelLabel: 'Seguir editando',
        confirmLabel: 'Descartar',
        tone: 'warning'
      })) return;
      if (!await AppUI.confirm({
        title: 'Confirmar descarte',
        message: 'Esta acción descartará definitivamente todos los cambios sin guardar. ¿Deseas continuar?',
        cancelLabel: 'Seguir editando',
        confirmLabel: 'Descartar definitivamente',
        confirmDelay: 500,
        tone: 'warning'
      })) return;
    }
    Alpine.store('modals').cerrar('form-modal');
  };

  window.abrirFormularioEdicion = async function (modulo, id) {
    const url = '/api/cargar-expediente?modulo=' + encodeURIComponent(modulo || 'expedientes') + '&id=' + encodeURIComponent(id);
    const done = new Promise(resolve => {
      const onAfter = event => {
        if (event.detail?.requestConfig?.path !== url) return;
        document.removeEventListener('htmx:afterRequest', onAfter);
        resolve(Boolean(event.detail?.successful));
      };
      document.addEventListener('htmx:afterRequest', onAfter);
    });
    Alpine.store('modals').cerrar('form-modal');
    try {
      htmx.ajax('GET', url, { target: '#form-expediente' }).catch(() => {});
      if (!(await done)) throw new Error('No se pudo cargar el registro.');
      window.abrirFormularioCargado(modulo, id, true);
    } catch (err) {
      Alpine.store('modals').abrir('form-modal');
      Alpine.store('toast').error(err.message || 'No se pudo cargar el registro.');
    }
  };

  window.prepararFormularioAntesGuardar = function () {
    const formElement = document.querySelector('#form-expediente [x-data]');
    const form = window.Alpine?.$data?.(formElement) || formElement?._x_dataStack?.[0];
    if (!form) return true;
    form.prepararObservaciones?.();
    form.serializarFrentesAdicionales?.();
    form.sincronizarFechas?.();
    return form.validarAntesGuardar ? form.validarAntesGuardar() : true;
  };

  window.guardarFormularioConConfirmacion = async function (modulo) {
    const formElement = document.querySelector('#form-expediente [x-data]');
    const form = window.Alpine?.$data?.(formElement) || formElement?._x_dataStack?.[0];
    form?.prepararObservaciones?.();
    form?.serializarFrentesAdicionales?.();
    form?.sincronizarFechas?.();
    const formData = new FormData(document.getElementById('form-expediente'));
    formData.set('confirmar_duplicado', '1');
    const url = '/api/guardar-expediente?modulo=' + encodeURIComponent(modulo || 'expedientes');
    let response;
    try {
      response = await fetch(url, {
        method: 'POST',
        headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
        body: new URLSearchParams(formData)
      });
    } catch (_) {
      window.Alpine?.store('toast')?.error('Error de conexión al guardar.');
      return;
    }
    let json = {};
    try { json = await response.json(); } catch (_) {}
    if (response.ok && json.success) {
      window.Alpine.store('toast').success('Registro guardado');
      window.Alpine.store('modals').cerrar('form-modal');
      window.refrescarTabla();
      window.refrescarPendientes?.();
      return;
    }
    if (response.status === 409 && json && json.duplicado) {
      await window.manejarDuplicado409(json, modulo);
      return;
    }
    window.Alpine.store('toast').error(json.error || 'Error al guardar');
  };

  window.manejarDuplicado409 = async function (response, modulo) {
    const duplicado = response.duplicado || {};
    const mensaje = response.error || 'Ya existe un registro con estos datos.';
    if (!duplicado.id) {
      window.Alpine.store('toast').error(mensaje);
      return;
    }
    if (await AppUI.confirm({
      title: 'Registro duplicado',
      message: mensaje,
      confirmLabel: 'Pasar a su formulario',
      cancelLabel: 'Guardar de todos modos',
      tone: 'warning'
    })) {
      await window.abrirFormularioEdicion(modulo, duplicado.id);
      return;
    }
    if (await AppUI.confirm({
      title: 'Guardar de todos modos',
      message: 'El registro se guardará aunque repita los datos indicados. ¿Deseas continuar?',
      confirmLabel: 'Guardar de todos modos',
      cancelLabel: 'Cancelar',
      tone: 'warning'
    })) {
      await window.guardarFormularioConConfirmacion(modulo);
    }
  };

  window.manejarErrorGuardado = function (event, modulo) {
    let json = null;
    try { json = JSON.parse(event.detail.xhr.responseText); } catch (_) {}
    if (event.detail.xhr.status === 409 && json && json.duplicado) {
      window.manejarDuplicado409(json, modulo);
      return;
    }
    window.Alpine.store('toast').error((json && json.error) || 'Error al guardar');
  };

  window.cerrarModalConEscape = async function (event) {
    if (event.key !== 'Escape') return;
    if (event.defaultPrevented || event.__appDialogHandled) return;
    const appDialog = document.getElementById('app-dialog');
    if (appDialog && !appDialog.classList.contains('hidden')) {
      event.preventDefault();
      event.__appDialogHandled = true;
      return;
    }
    const catalogos = document.getElementById('catalogos-modal');
    if (catalogos && !catalogos.classList.contains('hidden')) {
      event.preventDefault(); event.stopImmediatePropagation();
      cerrarGestionCatalogos();
      return;
    }
    const stack = Alpine.store('modals')?.stack || [];
    if (stack.at(-1) === 'manual-modal' || !stack.includes('form-modal')) return;
    event.preventDefault(); event.stopImmediatePropagation();
    await window.cerrarFormularioSeguro();
  };
  document.addEventListener('keydown', window.cerrarModalConEscape, true);

  let catalogoModulo = 'expedientes';
  const catalogoTablas = {
    gerencia: 'cat_gerencia', empresas: 'cat_empresas',
    superintendencia: 'cat_superintendencia', documento: 'cat_documento',
    tipo_documento: 'cat_tipo_documento', estado: 'cat_estado'
  };
  const catalogoTitulos = Object.freeze({
    gerencia: 'Gerencia', superintendencia: 'Superintendencia', documento: 'Documento',
    plan_contratacion: 'Plan Contratación', modalidad: 'Modalidad', art: 'ART',
    tipo_contrato: 'Tipo Contrato', estatus_detalle: 'Estatus Detalle',
    resultado_proceso: 'Resultado Proceso', empresas: 'Empresa', responsables: 'Emisor / Remitente'
  });
  const tituloCatalogo = key => catalogoTitulos[key] || (key.startsWith('cat_') ? key : key);
  const tablaCatalogo = key => catalogoTablas[key] || (key.startsWith('cat_') ? key : `cat_${key}`);
  let catalogosPromise;
  window.obtenerCatalogos = function () {
    if (!catalogosPromise) catalogosPromise = fetch('/api/catalogos').then(r => {
      if (!r.ok) throw new Error('Error de catálogo');
      return r.json();
    }).then(data => { window._catalogos = data; return data; }).catch(error => {
      catalogosPromise = null;
      AppUI.error('No se pudieron cargar los catálogos.');
      throw error;
    });
    return catalogosPromise;
  };

  window.abrirGestionCatalogos = async function (modulo) {
    catalogoModulo = modulo || document.querySelector('#active-module-val')?.value || 'expedientes';
    let catalogs;
    try { catalogs = await window.obtenerCatalogos(); } catch (_) { return; }
    const select = document.getElementById('catalogo-tabla');
    select.replaceChildren(...Object.keys(catalogs).map(k => {
      const option = document.createElement('option');
      option.value = k;
      option.textContent = tituloCatalogo(k);
      return option;
    }));
    renderCatalogos();
    document.getElementById('catalogos-modal').classList.remove('hidden');
    select.onchange = renderCatalogos;
  };
  window.cerrarGestionCatalogos = () => document.getElementById('catalogos-modal')?.classList.add('hidden');
  function renderCatalogos() {
    const tabla = document.getElementById('catalogo-tabla')?.value;
    const valores = (window._catalogos || {})[tabla] || [];
    const target = document.getElementById('catalogo-valores');
    if (!target) return;
      const visibles = tabla === 'documento'
        ? valores.filter(v => !v.modulo || v.modulo === 'global' || v.modulo === catalogoModulo)
        : valores;
      const create = document.getElementById('catalogo-crear');
      const status = document.getElementById('catalogos-status');
      if (create) {
        create.disabled = false;
        create.title = 'Crear valor de catálogo';
      }
      if (status) status.textContent = `${visibles.length} ${visibles.length === 1 ? 'valor disponible' : 'valores disponibles'}.`;
     target.replaceChildren(...visibles.map(v => {
      const row = document.createElement('div');
      row.className = 'flex items-center justify-between border-b border-gray-700 p-2';
      const left = document.createElement('span');
      left.className = 'flex items-center gap-2';
      const name = document.createElement('span');
      name.textContent = v.nombre;
      left.append(name);
      if (tabla === 'estatus_detalle') {
        const vis = v.visualizacion || '';
        const badge = document.createElement('span');
        badge.textContent = vis === 'firmado' ? 'Firmado' : vis === 'pendiente' ? 'Pendiente' : 'Sin cambio';
        badge.className = 'px-2 py-0.5 text-xs whitespace-nowrap ' + (vis === 'firmado' ? 'bg-emerald-500/20 text-emerald-400' : vis === 'pendiente' ? 'bg-yellow-500/20 text-yellow-400' : 'bg-gray-500/20 text-gray-400');
        left.append(badge);
      }
      const actions = document.createElement('span');
      const edit = document.createElement('button');
      edit.className = 'btn btn-xs btn-secondary'; edit.textContent = 'Editar';
       edit.onclick = () => editarCatalogoValor(v.id, v.nombre, v.id_gerencia, v.modulo, v.visualizacion);
      const remove = document.createElement('button');
      remove.className = 'btn btn-xs btn-danger'; remove.textContent = 'Eliminar';
      remove.onclick = () => eliminarCatalogoValor(v.id, v.nombre);
      actions.append(edit, ' ', remove); row.append(left, actions);
      return row;
     }));
   }
   async function postCatalogo(url, data) {
    try {
      const r = await fetch(url, { method: 'POST', headers: {'Content-Type': 'application/x-www-form-urlencoded'}, body: new URLSearchParams({...data, tabla: tablaCatalogo(data.tabla), modulo: catalogoModulo}) });
      const json = await r.json().catch(() => ({}));
      if (!r.ok) return { ok: false, error: json.error || 'Error de catálogo' };
      return { ok: true };
    } catch (error) { return { ok: false, error: error.message || 'Error de catálogo' }; }
  }
   async function mutarCatalogo(url, data) {
    const result = await postCatalogo(url, data);
    if (!result.ok) { AppUI.error(result.error || 'No se pudo modificar el catálogo.'); return false; }
    catalogosPromise = null;
    try { await window.obtenerCatalogos(); } catch (_) {}
    document.dispatchEvent(new CustomEvent('catalogos-actualizados'));
    renderCatalogos();
    return true;
  }
  async function pedirVisualizacion(value = '') {
    return AppUI.select({
      title: 'Visualizar como',
      label: 'Visualizar como',
      placeholder: 'Sin cambio',
      options: [{ value: 'pendiente', label: 'Pendiente' }, { value: 'firmado', label: 'Firmado' }],
      value: value || ''
    });
  }

  window.undoCatalogoActivo = async function (redo) {
    const response = await fetch('/api/modulo-' + (redo ? 'redo' : 'undo'), {
      method: 'POST',
      headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
      body: 'modulo=' + encodeURIComponent(catalogoModulo)
    });
    const result = await response.json();
    if (!response.ok || !result.success) {
      AppUI.warning(result.error || 'No hay acciones disponibles.');
      return;
    }
    Alpine.store('toast').success((redo ? 'Se rehizo: ' : 'Se deshizo: ') + (result.action || 'acción'));
    catalogosPromise = null;
    try { await window.obtenerCatalogos(); } catch (_) {}
    document.dispatchEvent(new CustomEvent('catalogos-actualizados'));
    renderCatalogos();
    window.refrescarTabla?.();
    window.actualizarEstadoUndo?.();
  };
  async function pedirGerencia(value = '') {
    const gerencias = window._catalogos?.gerencia || [];
    if (!gerencias.length) {
      await AppUI.warning('No hay gerencias disponibles.');
      return null;
    }
    return AppUI.select({
      title: 'Seleccionar gerencia',
      label: 'Gerencia',
      placeholder: 'Selecciona una gerencia',
      options: gerencias.map(item => ({ value: item.id, label: item.nombre })),
      value,
      required: true,
      requiredMessage: 'Selecciona una gerencia disponible.'
    });
  }
   window.crearCatalogoValor = async () => { const tabla = document.getElementById('catalogo-tabla').value; const nombre = await AppUI.prompt({title:'Nuevo valor', label:'Nombre', required:true}); if (!nombre) return; let extra = {}; if (tabla === 'superintendencia') { const gerencia = await pedirGerencia(); if (!gerencia) return; extra = {extra_col:'id_gerencia', extra_val: gerencia}; } else if (tabla === 'documento') { extra = {extra_col:'modulo', extra_val:catalogoModulo, modulo:catalogoModulo}; } else if (tabla === 'estatus_detalle') { const vis = await pedirVisualizacion(); if (vis) extra = {visualizacion: vis}; } if ((!extra.extra_val && tabla === 'superintendencia') || (tabla === 'documento' && !extra.modulo)) return; await mutarCatalogo('/api/guardar-catalogo', {tabla, nombre, ...extra}); };
    window.editarCatalogoValor = async (id, value, gerencia, modulo, visualizacion) => { const tabla = document.getElementById('catalogo-tabla').value; const nombre = await AppUI.prompt({title:'Editar valor', value, label:'Nombre', required:true}); if (!nombre) return; let extra = {}; if (tabla === 'superintendencia') { const supGerencia = await pedirGerencia(gerencia); if (!supGerencia) return; extra = {extra_col:'id_gerencia', extra_val: supGerencia}; } else if (tabla === 'documento') { extra = {extra_col:'modulo', extra_val:modulo || 'global'}; } else if (tabla === 'estatus_detalle') { const vis = await pedirVisualizacion(visualizacion); if (vis) extra = {visualizacion: vis}; } await mutarCatalogo('/api/actualizar-catalogo', {tabla, id, nombre, ...extra}); };
  window.eliminarCatalogoValor = async (id, value) => {
    const tabla = document.getElementById('catalogo-tabla').value;
    if (!await AppUI.confirm({title:'Eliminar catálogo', message:`¿Eliminar “${value}”? Esta acción puede afectar registros existentes.`, tone:'danger', confirmLabel:'Eliminar'})) return;
    let result = await postCatalogo('/api/eliminar-catalogo', {tabla, id});
    if (!result.ok && /utilizado/.test(result.error || '')) {
      const conRegistros = await AppUI.confirm({
        title: 'Valor en uso',
        message: `“${value}” está en uso. ¿Eliminar también los registros de la hoja activa que usan este valor?`,
        tone: 'danger',
        confirmLabel: 'Eliminar también los registros'
      });
      if (!conRegistros) return;
      result = await postCatalogo('/api/eliminar-catalogo', {tabla, id, con_registros: '1'});
    }
    if (!result.ok) { AppUI.error(result.error || 'No se pudo eliminar el valor.'); return; }
    catalogosPromise = null;
    try { await window.obtenerCatalogos(); } catch (_) {}
    document.dispatchEvent(new CustomEvent('catalogos-actualizados'));
    renderCatalogos();
  };
  document.addEventListener('catalogos-actualizados', async () => document.querySelectorAll('[data-catalog-name]').forEach(select => {
    const selected = select.value, items = (window._catalogos || {})[select.dataset.catalogName] || [];
     const data = select.closest('[x-data]')?._x_dataStack?.[0];
     let formulario;
     for (let node = select; node && !formulario; node = node.parentElement) {
       formulario = node._x_dataStack?.find(value => typeof value?.quitarDocumento === 'function');
     }
      if (data && 'superintendencias' in data) {
         const catalogos = window._catalogos || {};
         const gerenciasPermitidas = 'gerenciasPermitidas' in data
           ? new Set((data.gerenciasPermitidas || []).map(g => String(g)))
           : 'gerencias' in data
             ? new Set((data.gerencias || []).map(g => String(g.id)))
          : new Set((catalogos.gerencia || []).map(g => String(g.id)));
         if ('gerencias' in data) data.gerencias = (catalogos.gerencia || []).filter(g => gerenciasPermitidas.has(String(g.id)));
          data.superintendencias = (catalogos.superintendencia || []).filter(s =>
            gerenciasPermitidas.has(String(s.id_gerencia))
          );
      }
       let visibles = items.filter(i => !i.modulo || i.modulo === 'global' || i.modulo === (data?.modulo || catalogoModulo));
       if (select.dataset.catalogName === 'estatus_detalle') {
         visibles = visibles.filter(i => i.nombre !== 'PENDIENTE' && i.nombre !== 'FIRMADO');
       }
       if (select.dataset.catalogName === 'documento' && formulario) {
         const modulo = formulario.modulo || data?.modulo || catalogoModulo;
         const validItems = new Map(items
            .filter(i => !i.modulo || i.modulo === 'global' || i.modulo === modulo)
            .map(i => [String(i.id), i]));
         const documentos = formulario.documentosSeleccionados || [];
         const reconciliados = documentos
           .filter(documento => validItems.has(String(documento.id)))
           .map(documento => ({ ...documento, nombre: validItems.get(String(documento.id)).nombre }));
         const cambiaron = reconciliados.length !== documentos.length || reconciliados.some((documento, index) => documento.nombre !== documentos[index]?.nombre);
         if (cambiaron) formulario.documentosSeleccionados = reconciliados;
       }
       if (select.dataset.catalogName === 'gerencia') {
         const permitidas = new Set([...select.options].map(option => String(option.value || '')).filter(Boolean));
         visibles = visibles.filter(i => permitidas.has(String(i.id)));
      } else if (select.dataset.catalogName === 'superintendencia' && data?.gerenciasPermitidas) {
         const permitidas = new Set(data.gerenciasPermitidas.map(g => String(g)));
         visibles = visibles.filter(i => permitidas.has(String(i.id_gerencia)));
      }
      if (data && 'superintendencias' in data && select.dataset.catalogName === 'superintendencia') {
        const disponibles = typeof data.superintendenciasFiltradas !== 'undefined'
          ? data.superintendenciasFiltradas
          : data.superintendencias;
        if (selected && !disponibles.some(i => String(i.id) === String(selected))) {
          select.value = '';
          select.dispatchEvent(new Event('change', { bubbles: true }));
        }
        return;
      }
      select.replaceChildren(new Option('', ''));
      visibles.forEach(i => { const option = new Option(i.nombre, i.id); if (i.id_gerencia) option.dataset.idGerencia = i.id_gerencia; if (i.modulo) option.dataset.modulo = i.modulo; if (i.visualizacion) option.dataset.visualizacion = i.visualizacion; select.appendChild(option); });
     const selectedExists = visibles.some(i => String(i.id) === String(selected));
     select.value = selectedExists ? selected : '';
     if (!selectedExists && selected) {
        if (select.dataset.catalogName === 'documento' && formulario) {
          formulario.quitarDocumento(selected);
        }
       select.dispatchEvent(new Event('change', { bubbles: true }));
     }
  }));
});
