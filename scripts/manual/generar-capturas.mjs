#!/usr/bin/env node

import { spawn } from 'node:child_process';
import { mkdir, rm } from 'node:fs/promises';
import net from 'node:net';
import path from 'node:path';
import process from 'node:process';
import { fileURLToPath } from 'node:url';
import { randomUUID } from 'node:crypto';
import { launchChromium } from './navegador.mjs';

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const root = path.resolve(scriptDir, '../..');
const host = process.env.MANUAL_HOST || '127.0.0.1';
const requestedPort = Number.parseInt(process.env.MANUAL_PORT || '0', 10);
if (!Number.isInteger(requestedPort) || requestedPort < 0 || requestedPort > 65535) throw new Error('MANUAL_PORT no es valido');

let port = requestedPort;
let baseURL;
const database = path.resolve(process.env.MANUAL_DEMO_DB || path.join(root, 'build/baseaccess-demo.db'));
// Tema de las capturas: 'dark' (canónico) o 'light' (variante clara del manual).
// Con 'light' las imágenes se guardan en docs/manual/img/light/.
const tema = process.env.MANUAL_TEMA === 'light' ? 'light' : 'dark';
const outputDirBase = path.resolve(process.env.MANUAL_SCREENSHOTS_DIR || path.join(root, 'docs/manual/img'));
const outputDir = tema === 'light' ? path.join(outputDirBase, 'light') : outputDirBase;
const validateOnly = process.argv.includes('--validate-only');
const moduleChapters = [
  ['expedientes', 'expedientes', 'Control Docs. Presidencia'], ['requisiciones', 'requisiciones', 'Requisición de Materiales'],
  ['memorandums', 'memorandums', 'Memorándums'], ['recobros', 'recobros', 'Recobros'], ['valuaciones', 'valuaciones', 'Valuaciones'],
  ['aprobacion_jd', 'aprobacion-jd', 'Aprobación JD'], ['certificacion_bdu', 'certificacion-bdu', 'Certificación BDU'],
  ['vacaciones', 'vacaciones', 'Vacaciones'], ['reposos_medicos', 'reposos-medicos', 'Reposos Médicos'],
];
let server;
let browser;
let portReservation;
let serverOutput = '';
let serverError;
let shuttingDown = false;
const serverExecutable = path.join(root, 'build', `manual-server-${process.pid}${process.platform === 'win32' ? '.exe' : ''}`);
const smokeToken = randomUUID();
const smokeReadyPath = '/__manual-smoke-ready';

async function reservePort() {
  const reservation = net.createServer();
  await new Promise((resolve, reject) => {
    reservation.once('error', reject);
    reservation.listen({ host, port }, resolve);
  });
  port = reservation.address().port;
  portReservation = reservation;
}

async function releasePort() {
  const reservation = portReservation;
  portReservation = null;
  if (reservation) await new Promise(resolve => reservation.close(resolve));
}

async function buildServer() {
  await mkdir(path.dirname(serverExecutable), { recursive: true });
  let output = '';
  const build = spawn('go', ['build', '-o', serverExecutable, '.'], {
    cwd: root,
    stdio: ['ignore', 'pipe', 'pipe'],
  });
  for (const stream of [build.stdout, build.stderr]) {
    stream.setEncoding('utf8');
    stream.on('data', chunk => { output = (output + chunk).slice(-16_384); });
  }
  const result = await new Promise((resolve, reject) => {
    build.once('error', reject);
    build.once('close', (code, signal) => resolve({ code, signal }));
  });
  if (result.code !== 0) {
    const detail = output.trim().split('\n').slice(-8).join('\n');
    throw new Error(`No se pudo compilar el servidor${result.signal ? ` (${result.signal})` : ''}.${detail ? `\n${detail}` : ''}`);
  }
}

function stopServer(signal = 'SIGTERM') {
  if (!server || server.exitCode !== null) return;
  try {
    if (process.platform === 'win32') server.kill(signal);
    else process.kill(-server.pid, signal);
  } catch (error) {
    if (error.code !== 'ESRCH') throw error;
  }
}

async function waitForServer(timeoutMs = 90_000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    if (serverError) throw serverError;
    if (server.exitCode !== null) throw new Error(`El servidor termino antes de iniciar.\n${serverOutput}`);
    try {
      const response = await fetch(`${baseURL}${smokeReadyPath}`, { signal: AbortSignal.timeout(1_000) });
      if (response.ok && (await response.text()) === smokeToken) return;
    } catch {
      // El proceso puede estar compilando todavia.
    }
    await new Promise(resolve => setTimeout(resolve, 250));
  }
  throw new Error(`El servidor no respondio en ${baseURL}.\n${serverOutput}`);
}

async function waitForUI(page) {
  await page.waitForFunction(() => Boolean(window.htmx && window.Alpine && document.body?._x_dataStack?.length));
  await page.waitForFunction(() => document.querySelectorAll('.htmx-request').length === 0);
  await page.evaluate(() => document.fonts?.ready);
}

async function ensureNormalFormLayout(page) {
  const changed = await page.evaluate(() => {
    const button = Array.from(document.querySelectorAll('#form-expediente button'))
      .find(element => /Orden Excel: ON/.test(element.textContent || ''));
    if (!button) return false;
    button.click();
    return true;
  });
  if (!changed) return;
  await page.waitForFunction(() => {
    const button = Array.from(document.querySelectorAll('#form-expediente button'))
      .find(element => /Orden Excel: OFF/.test(element.textContent || ''));
    const fieldset = document.querySelector('#form-expediente [data-fieldset="general"]');
    if (!button || !fieldset) return false;
    const style = getComputedStyle(fieldset);
    const rect = fieldset.getBoundingClientRect();
    return style.display !== 'none'
      && style.visibility !== 'hidden'
      && rect.width > 0
      && rect.height > 0;
  });
}

async function validateFormHistory(page) {
  const gerencia = page.locator('#f-id_gerencia');
  const superintendencia = page.locator('#f-id_superintendencia');
  const documento = page.locator('[data-catalog-name="documento"]');
  const currency = page.locator('#f-presupuesto_base_bs');
  const settleHistory = async () => {
    await page.waitForTimeout(300);
    await page.waitForFunction(() => {
      const formElement = document.querySelector('#form-expediente [x-data]');
      const form = window.Alpine?.$data?.(formElement) || formElement?._x_dataStack?.[0];
      const history = window.Alpine?.store('history');
      if (!form?._historyCtx || !history) return false;
      const snapshots = history.load(form._historyCtx).undo;
      if (!snapshots.length) return false;
      const latest = JSON.parse(snapshots[snapshots.length - 1]);
      return String(latest.registro?.id_gerencia || '') === String(form.registro?.id_gerencia || '')
        && String(latest.registro?.id_superintendencia || '') === String(form.registro?.id_superintendencia || '');
    });
    await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
  };
  const applyHistory = async (selector, shortcut = '') => {
    const applied = page.evaluate(() => new Promise((resolve, reject) => {
      const timeout = setTimeout(() => {
        window.removeEventListener('baseaccess-history-apply', onApply);
        reject(new Error('El formulario no notificó la aplicación del historial'));
      }, 10_000);
      const onApply = () => {
        clearTimeout(timeout);
        requestAnimationFrame(() => requestAnimationFrame(resolve));
      };
      window.addEventListener('baseaccess-history-apply', onApply, { once: true });
    }));
    const action = shortcut ? page.keyboard.press(shortcut) : page.locator(selector).click();
    await Promise.all([applied, action]);
  };
  const readState = () => page.evaluate(() => {
    const formElement = document.querySelector('#form-expediente [x-data]');
    const form = window.Alpine?.$data?.(formElement) || formElement?._x_dataStack?.[0];
    const inspect = (selector, field) => {
      const select = document.querySelector(selector);
      if (!select || !form?.registro) throw new Error(`No se encontró ${selector} o el registro activo`);
      return {
        value: String(select.value || ''),
        text: select.selectedOptions[0]?.textContent?.trim() || '',
        registro: String(form.registro[field] || ''),
      };
    };
    const currencyInput = document.querySelector('#f-presupuesto_base_bs');
    const currencyRaw = String(currencyInput?.dataset.raw ?? '');
    const currencyRegistro = String(form.registro?.presupuesto_base_bs ?? '');
    const normalizedCurrency = currencyRegistro.replace(/,/g, '.').replace(/[^0-9.]/g, '');
    const lastCurrencyDot = normalizedCurrency.lastIndexOf('.');
    const numericCurrency = Number(lastCurrencyDot < 0
      ? normalizedCurrency
      : normalizedCurrency.slice(0, lastCurrencyDot).replace(/\./g, '') + normalizedCurrency.slice(lastCurrencyDot));
    return {
      gerencia: inspect('#f-id_gerencia', 'id_gerencia'),
      superintendencia: inspect('#f-id_superintendencia', 'id_superintendencia'),
      superintendenciaOptions: Array.from(document.querySelectorAll('#f-id_superintendencia option'))
        .filter(option => option.value).length,
      superintendenciaDisabled: document.querySelector('#f-id_superintendencia').disabled,
      dirty: Boolean(form.tieneCambios?.()),
      formSnapshot: form._formSnapshot(),
      autoObs: form.autoObs,
      pendingObs: JSON.parse(JSON.stringify(form._pendingObs)),
      currency: {
        value: String(currencyInput?.value ?? ''),
        raw: currencyRaw,
        registro: currencyRegistro,
        formatted: currencyRegistro && Number.isFinite(numericCurrency)
          ? numericCurrency.toLocaleString('es-ES', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
          : currencyRegistro,
      },
    };
  });
  const assertSelection = (field, actual, expected, action) => {
    if (actual[field].value !== expected[field].value || actual[field].text !== expected[field].text) {
      throw new Error(`${action} no restauró ${field}: ${actual[field].value} / ${actual[field].text}; esperado ${expected[field].value} / ${expected[field].text}`);
    }
    if (actual[field].registro !== actual[field].value) {
      throw new Error(`${action} dejó ${field} incoherente entre registro y selector: ${actual[field].registro} / ${actual[field].value}`);
    }
  };
  const assertDirty = (actual, expected, action) => {
    if (actual.dirty !== expected.dirty) {
      throw new Error(`${action} dejó el estado dirty en ${actual.dirty}; esperado ${expected.dirty}`);
    }
  };
  const assertAutomaticObservationState = (actual, expected, action) => {
    if (actual.formSnapshot !== expected.formSnapshot) {
      throw new Error(`${action} no restauró exactamente _formSnapshot`);
    }
    assertDirty(actual, expected, action);
    if (actual.autoObs !== expected.autoObs) {
      throw new Error(`${action} dejó autoObs en ${JSON.stringify(actual.autoObs)}; esperado ${JSON.stringify(expected.autoObs)}`);
    }
    if (JSON.stringify(actual.pendingObs) !== JSON.stringify(expected.pendingObs)) {
      throw new Error(`${action} dejó pendingObs en ${JSON.stringify(actual.pendingObs)}; esperado ${JSON.stringify(expected.pendingObs)}`);
    }
  };
  const assertCurrency = (actual, expected, action, focused = false) => {
    if (actual.currency.registro !== expected.currency.registro || actual.currency.raw !== expected.currency.registro) {
      throw new Error(`${action} dejó el monto incoherente entre registro y data-raw: ${actual.currency.registro} / ${actual.currency.raw}; esperado ${expected.currency.registro}`);
    }
    const expectedValue = focused ? expected.currency.registro : expected.currency.formatted;
    if (actual.currency.value !== expectedValue) {
      throw new Error(`${action} dejó el valor visible en ${actual.currency.value}; esperado ${expectedValue}`);
    }
  };

  await gerencia.waitFor();
  await superintendencia.waitFor();
  await currency.waitFor();
  const original = await readState();
  assertSelection('gerencia', original, original, 'El estado inicial');
  assertSelection('superintendencia', original, original, 'El estado inicial');
  const available = await page.evaluate(() => {
    const gerenciaSelect = document.querySelector('#f-id_gerencia');
    const superSelect = document.querySelector('#f-id_superintendencia');
    // Con el orden de Excel activo por defecto, los selects se mueven fuera
    // del contenedor x-data al contenedor plano; el componente
    // filtroSuperintendencias (con el array de superintendencias) sigue vivo
    // en su contenedor original.
    const filterElement = superSelect?.closest('[x-data]')
      || document.querySelector('[x-data^="filtroSuperintendencias"]');
    const filter = window.Alpine?.$data?.(filterElement) || filterElement?._x_dataStack?.[0];
    return {
      gerencias: Array.from(gerenciaSelect?.options || [])
        .filter(option => option.value)
        .map(option => ({ value: String(option.value), text: option.textContent?.trim() || '' })),
      superintendencias: Array.from(filter?.superintendencias || [])
        .map(option => ({
          value: String(option.id || ''),
          text: String(option.nombre || '').trim(),
          gerencia: String(option.id_gerencia || ''),
        }))
        .filter(option => option.value && option.gerencia),
    };
  });
  const gerenciasWithSuper = available.gerencias.filter(candidate =>
    available.superintendencias.some(option => option.gerencia === candidate.value)
  );
  const baselineGerencia = gerenciasWithSuper.find(candidate => candidate.value === original.gerencia.value)
    || gerenciasWithSuper[0];
  if (!baselineGerencia) throw new Error('No hay gerencias con superintendencias disponibles para validar el historial del formulario');
  const baselineSupers = available.superintendencias.filter(option => option.gerencia === baselineGerencia.value);
  const baselineSuperintendencia = baselineSupers.find(candidate => candidate.value === original.superintendencia.value)
    || baselineSupers[0];
  const alternativeGerencia = available.gerencias.find(candidate => candidate.value !== baselineGerencia.value);
  if (!alternativeGerencia) throw new Error('No hay otra gerencia disponible para validar el historial del formulario');
  const alternativeSuperintendencia = baselineSupers.find(candidate => candidate.value !== baselineSuperintendencia.value)
    || { value: '', text: '' };
  const baselineExpected = {
    gerencia: baselineGerencia,
    superintendencia: baselineSuperintendencia,
  };

  try {
    if (original.gerencia.value !== baselineGerencia.value) {
      await gerencia.selectOption(baselineGerencia.value);
      await settleHistory();
    }
    const beforeBaselineSuper = await readState();
    if (beforeBaselineSuper.superintendencia.value !== baselineSuperintendencia.value) {
      await superintendencia.selectOption(baselineSuperintendencia.value);
      await settleHistory();
    }
    const baseline = await readState();
    assertSelection('gerencia', baseline, baselineExpected, 'El estado base');
    assertSelection('superintendencia', baseline, baselineExpected, 'El estado base');

    const alternativeCurrency = baseline.currency.registro === '987654.32' ? '876543.21' : '987654.32';
    await currency.fill(alternativeCurrency);
    const currencyChanged = await readState();
    if (currencyChanged.currency.registro !== alternativeCurrency || currencyChanged.currency.raw !== alternativeCurrency) {
      throw new Error(`Editar el monto no sincronizó registro y data-raw: ${currencyChanged.currency.registro} / ${currencyChanged.currency.raw}`);
    }
    assertCurrency(currencyChanged, currencyChanged, 'Editar el monto', true);

    await applyHistory('#btn-form-undo');
    const currencyUndone = await readState();
    assertCurrency(currencyUndone, baseline, 'Deshacer inmediatamente el monto');

    await applyHistory('#btn-form-redo');
    const currencyRedone = await readState();
    assertCurrency(currencyRedone, currencyChanged, 'Rehacer inmediatamente el monto');

    await currency.focus();
    assertCurrency(await readState(), currencyChanged, 'Enfocar el monto rehecho', true);
    await currency.blur();
    assertCurrency(await readState(), currencyChanged, 'Desenfocar el monto rehecho');

    await applyHistory('#btn-form-undo');
    assertCurrency(await readState(), baseline, 'Restaurar el monto base');

    const alternativeDocument = await page.evaluate(() => {
      const formElement = document.querySelector('#form-expediente [x-data]');
      const form = window.Alpine?.$data?.(formElement) || formElement?._x_dataStack?.[0];
      const selected = new Set((form?.documentosSeleccionados || []).map(item => String(item.id)));
      const option = Array.from(document.querySelectorAll('[data-catalog-name="documento"] option'))
        .find(item => item.value && !selected.has(String(item.value)));
      return option ? String(option.value) : '';
    });
    if (!alternativeDocument) throw new Error('No hay otro documento disponible para validar las observaciones automáticas');
    await documento.selectOption(alternativeDocument);
    await page.evaluate(() => window.Alpine.nextTick());
    const documentChanged = await readState();
    if (documentChanged.formSnapshot === baseline.formSnapshot
      || documentChanged.autoObs === baseline.autoObs
      || documentChanged.pendingObs.Documento !== true) {
      throw new Error('Seleccionar un documento no generó el estado de observación automática esperado');
    }

    await applyHistory('#btn-form-undo');
    const documentUndone = await readState();
    assertAutomaticObservationState(documentUndone, baseline, 'Deshacer inmediatamente el documento');

    await applyHistory('#btn-form-redo');
    const documentRedone = await readState();
    assertAutomaticObservationState(documentRedone, documentChanged, 'Rehacer inmediatamente el documento');

    await applyHistory('#btn-form-undo');
    const documentRestored = await readState();
    assertAutomaticObservationState(documentRestored, baseline, 'Restaurar el documento base');

    await superintendencia.selectOption(alternativeSuperintendencia.value);
    await settleHistory();
    const superintendenciaChanged = await readState();
    if (superintendenciaChanged.superintendencia.value === baseline.superintendencia.value) {
      throw new Error('No se pudo cambiar la superintendencia para validar el historial del formulario');
    }
    if (superintendenciaChanged.superintendencia.value !== alternativeSuperintendencia.value
      || superintendenciaChanged.superintendencia.text !== alternativeSuperintendencia.text) {
      throw new Error(`No se aplicó la superintendencia alternativa: ${superintendenciaChanged.superintendencia.value} / ${superintendenciaChanged.superintendencia.text}`);
    }
    assertSelection('superintendencia', superintendenciaChanged, superintendenciaChanged, 'El cambio de superintendencia');

    await applyHistory('#btn-form-undo');
    const superintendenciaUndone = await readState();
    assertSelection('superintendencia', superintendenciaUndone, baseline, 'Deshacer');

    await applyHistory('#btn-form-redo');
    const superintendenciaRedone = await readState();
    assertSelection('superintendencia', superintendenciaRedone, superintendenciaChanged, 'Rehacer');

    await applyHistory('#btn-form-undo');
    const restoredBeforeGerencia = await readState();
    assertSelection('superintendencia', restoredBeforeGerencia, baseline, 'Deshacer antes de cambiar gerencia');

    await gerencia.selectOption('');
    await page.evaluate(() => window.Alpine.nextTick());
    const blankGerencia = await readState();
    assertSelection('gerencia', blankGerencia, blankGerencia, 'Vaciar la gerencia');
    assertSelection('superintendencia', blankGerencia, blankGerencia, 'Vaciar la gerencia');
    if (blankGerencia.superintendencia.value || blankGerencia.superintendenciaOptions !== 0) {
      throw new Error(`Una gerencia vacía dejó superintendencia u opciones disponibles: ${blankGerencia.superintendencia.value} / ${blankGerencia.superintendenciaOptions}`);
    }
    if (!blankGerencia.superintendenciaDisabled) throw new Error('La superintendencia debe estar deshabilitada sin gerencia');

    await applyHistory(null, 'Control+z');
    const blankGerenciaUndone = await readState();
    assertSelection('gerencia', blankGerenciaUndone, baseline, 'Deshacer inmediatamente la gerencia vacía');
    assertSelection('superintendencia', blankGerenciaUndone, baseline, 'Deshacer inmediatamente la gerencia vacía');
    assertDirty(blankGerenciaUndone, baseline, 'Deshacer inmediatamente la gerencia vacía');

    await applyHistory('#btn-form-redo');
    const blankGerenciaRedone = await readState();
    assertSelection('gerencia', blankGerenciaRedone, blankGerencia, 'Rehacer la gerencia vacía');
    assertSelection('superintendencia', blankGerenciaRedone, blankGerencia, 'Rehacer la gerencia vacía');
    assertDirty(blankGerenciaRedone, blankGerencia, 'Rehacer la gerencia vacía');
    if (blankGerenciaRedone.superintendenciaOptions !== 0 || !blankGerenciaRedone.superintendenciaDisabled) {
      throw new Error('Rehacer la gerencia vacía restauró opciones de superintendencia seleccionables');
    }

    await applyHistory('#btn-form-undo');
    const baselineRestored = await readState();
    assertSelection('gerencia', baselineRestored, baseline, 'Restaurar el estado base');
    assertSelection('superintendencia', baselineRestored, baseline, 'Restaurar el estado base');
    assertDirty(baselineRestored, baseline, 'Restaurar el estado base');

    await gerencia.selectOption(alternativeGerencia.value);
    await settleHistory();
    const gerenciaChanged = await readState();
    if (gerenciaChanged.gerencia.value !== alternativeGerencia.value || gerenciaChanged.gerencia.text !== alternativeGerencia.text) {
      throw new Error(`No se aplicó la gerencia alternativa: ${gerenciaChanged.gerencia.value} / ${gerenciaChanged.gerencia.text}`);
    }
    assertSelection('gerencia', gerenciaChanged, gerenciaChanged, 'El cambio de gerencia');
    if (gerenciaChanged.superintendencia.value || gerenciaChanged.superintendencia.registro) {
      throw new Error(`Cambiar gerencia no limpió la superintendencia del registro y selector: ${gerenciaChanged.superintendencia.registro} / ${gerenciaChanged.superintendencia.value}`);
    }

    await applyHistory('#btn-form-undo');
    const gerenciaUndone = await readState();
    assertSelection('gerencia', gerenciaUndone, baseline, 'Deshacer el cambio de gerencia');
    assertSelection('superintendencia', gerenciaUndone, baseline, 'Deshacer el cambio de gerencia');
  } finally {
    await page.evaluate(async state => {
      const formElement = document.querySelector('#form-expediente [x-data]');
      const form = window.Alpine?.$data?.(formElement) || formElement?._x_dataStack?.[0];
      if (!form?.registro) return;
      form.registro.id_gerencia = state.gerencia.value;
      await window.Alpine.nextTick();
      form.registro.id_superintendencia = state.superintendencia.value;
      await window.Alpine.nextTick();
    }, original);
    await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
  }
}

async function validateTableThemes(page) {
  const parseColor = value => {
    const channels = value.match(/[\d.]+/g)?.slice(0, 3).map(Number);
    if (channels?.length !== 3 || channels.some(channel => !Number.isFinite(channel))) {
      throw new Error(`Color calculado inesperado: ${value}`);
    }
    return channels;
  };
  const luminance = value => {
    const [red, green, blue] = parseColor(value).map(channel => {
      const normalized = channel / 255;
      return normalized <= 0.04045 ? normalized / 12.92 : ((normalized + 0.055) / 1.055) ** 2.4;
    });
    return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
  };
  const colorDistance = (left, right) => {
    const a = parseColor(left);
    const b = parseColor(right);
    return Math.hypot(a[0] - b[0], a[1] - b[1], a[2] - b[2]);
  };
  const contrastRatio = (foreground, background) => {
    const lighter = Math.max(luminance(foreground), luminance(background));
    const darker = Math.min(luminance(foreground), luminance(background));
    return (lighter + 0.05) / (darker + 0.05);
  };
  const assertDistinct = (theme, layers) => {
    for (let left = 0; left < layers.length; left += 1) {
      for (let right = left + 1; right < layers.length; right += 1) {
        if (colorDistance(layers[left][1], layers[right][1]) < 8) {
          throw new Error(`Fondos ${layers[left][0]} y ${layers[right][0]} poco distinguibles en tema ${theme}: ${layers[left][1]} / ${layers[right][1]}`);
        }
      }
    }
  };
  const assertDarkerThanLegacy = (layers) => {
    const minimumLuminance = 0.012;
    for (const [layer, color, legacyColor] of layers) {
      const current = luminance(color);
      const legacy = luminance(legacyColor);
      const minimumReduction = Math.max(0.015, legacy * 0.15);
      if (legacy - current < minimumReduction) {
        throw new Error(`El fondo oscuro de ${layer} no es materialmente más oscuro que antes: ${color} (luminancia ${current.toFixed(3)}; anterior ${legacy.toFixed(3)})`);
      }
      if (current < minimumLuminance) {
        throw new Error(`El fondo oscuro de ${layer} perdió detalle por ser casi negro: ${color} (luminancia ${current.toFixed(3)})`);
      }
    }
  };
  const assertGanttTextContrast = (layers) => {
    for (const [layer, colors] of layers) {
      const ratio = contrastRatio(colors.text, colors.background);
      if (ratio < 4.5) {
        throw new Error(`Contraste insuficiente en ${layer} del Gantt oscuro: ${ratio.toFixed(2)} (mínimo 4.5; texto ${colors.text}; fondo ${colors.background})`);
      }
    }
  };
  const assertContrast = (theme, layers) => {
    for (const [layer, colors, minimum = 4.5] of layers) {
      const ratio = contrastRatio(colors.text, colors.background);
      if (ratio + 0.05 < minimum) {
        throw new Error(`Contraste insuficiente en ${layer} para tema ${theme}: ${ratio.toFixed(2)} (mínimo ${minimum.toFixed(1)}; texto ${colors.text}; fondo ${colors.background})`);
      }
    }
  };
  const assertDividerContrast = (theme, layers) => {
    for (const [layer, colors] of layers) {
      const ratio = contrastRatio(colors.text, colors.background);
      if (ratio < 3) {
        throw new Error(`Contraste insuficiente en divisor ${layer} de Ruta para tema ${theme}: ${ratio.toFixed(2)} (mínimo 3.0; divisor ${colors.text}; fondo ${colors.background})`);
      }
    }
  };
  const setTheme = async theme => {
    const changed = await page.evaluate(nextTheme => {
      const shell = document.body?._x_dataStack?.find(component => typeof component.setTheme === 'function');
      if (!shell) return false;
      shell.setTheme(nextTheme);
      return true;
    }, theme);
    if (!changed) throw new Error('No se encontró el mecanismo setTheme de la aplicación');
    await page.waitForFunction(expected => (
      document.body.dataset.theme === expected
      && localStorage.getItem('baseaccess_theme') === expected
    ), theme);
    await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
    await page.waitForTimeout(250);
  };
  const readTheme = () => page.evaluate(() => {
    const tableBody = document.querySelector('#tabla-cuerpo');
    const table = tableBody?.closest('table');
    const row = tableBody?.querySelector('tr:not([id^="subfila-"])');
    const required = (element, name) => {
      if (!element) throw new Error(`No se encontró ${name} para validar el tema`);
      return element;
    };
    const effectiveBackground = (element, name) => {
      let current = required(element, name);
      while (current) {
        const color = getComputedStyle(current).backgroundColor;
        const channels = color.match(/[\d.]+/g)?.map(Number) || [];
        if (channels.length < 4 || channels[3] > 0.01) return color;
        current = current.parentElement;
      }
      throw new Error(`No se encontró un fondo visible para ${name}`);
    };
    const inspect = (element, name) => {
      const target = required(element, name);
      return {
        background: effectiveBackground(target, name),
        text: getComputedStyle(target).color,
      };
    };
    const optionalInspect = (element, name) => element ? inspect(element, name) : null;
    return {
      page: effectiveBackground(document.body, 'la página'),
      container: effectiveBackground(document.querySelector('#vista-tabla > div'), 'el contenedor de la tabla'),
      table: effectiveBackground(table, 'la tabla'),
      header: effectiveBackground(table?.querySelector('thead tr'), 'el encabezado de la tabla'),
      row: effectiveBackground(row, 'las filas de la tabla'),
      primaryButton: effectiveBackground(document.querySelector('#modulo-botones .btn-primary'), 'el botón primario'),
      secondaryButton: effectiveBackground(document.querySelector('#modulo-botones .btn-secondary'), 'el botón secundario'),
      contrast: {
        normalText: inspect(row?.querySelector('td.text-gray-400, td.text-gray-300, td.text-gray-200'), 'el texto normal de la tabla'),
        editIcon: inspect(row?.querySelector('button[title="Editar"] i'), 'el icono de edición'),
        pinIcon: inspect(row?.querySelector('button[title="Anclar"] i'), 'el icono de estado fijado'),
        amberNumeric: optionalInspect(tableBody?.querySelector('.text-amber-400.font-mono'), 'el texto numérico ámbar'),
        tealNumeric: optionalInspect(tableBody?.querySelector('.text-teal-400.font-mono'), 'el texto numérico teal'),
      },
    };
  });
  const readLightErrorTheme = () => page.evaluate(() => {
    const required = (element, name) => {
      if (!element) throw new Error(`No se encontró ${name} para validar el contraste de error`);
      return element;
    };
    const effectiveBackground = (element, name) => {
      let current = required(element, name);
      while (current) {
        const color = getComputedStyle(current).backgroundColor;
        const channels = color.match(/[\d.]+/g)?.map(Number) || [];
        if (channels.length < 4 || channels[3] > 0.01) return color;
        current = current.parentElement;
      }
      throw new Error(`No se encontró un fondo visible para ${name}`);
    };
    const inspect = (element, name) => {
      const target = required(element, name);
      return {
        background: effectiveBackground(target, name),
        text: getComputedStyle(target).color,
      };
    };
    const historyContainer = required(document.querySelector('#historial-cuerpo'), 'el contenedor del historial');
    const historyError = document.createElement('div');
    historyError.className = 'history-error';
    historyError.textContent = 'No se pudo cargar el historial.';
    historyContainer.append(historyError);
    try {
      return {
        appDialog: inspect(document.querySelector('#app-dialog-error'), 'el error del diálogo'),
        history: inspect(historyError, 'el error del historial'),
      };
    } finally {
      historyError.remove();
    }
  });
  const readGeneralFormLegend = () => page.evaluate(() => {
    const legend = document.querySelector('#form-expediente [data-fieldset="general"] legend');
    if (!legend) throw new Error('No se encontró la leyenda de Información General para validar su contraste');
    let current = legend;
    let background;
    while (current) {
      const color = getComputedStyle(current).backgroundColor;
      const channels = color.match(/[\d.]+/g)?.map(Number) || [];
      if (channels.length < 4 || channels[3] > 0.01) {
        background = color;
        break;
      }
      current = current.parentElement;
    }
    if (!background) throw new Error('No se encontró un fondo visible para la leyenda de Información General');
    return { background, text: getComputedStyle(legend).color };
  });
  const readRouteTheme = () => page.evaluate(() => {
    const required = (element, name) => {
      if (!element) throw new Error(`No se encontró ${name} para validar el tema de Ruta de Procesos`);
      return element;
    };
    const effectiveBackground = (element, name) => {
      let current = required(element, name);
      while (current) {
        const color = getComputedStyle(current).backgroundColor;
        const channels = color.match(/[\d.]+/g)?.map(Number) || [];
        if (channels.length < 4 || channels[3] > 0.01) return color;
        current = current.parentElement;
      }
      throw new Error(`No se encontró un fondo visible para ${name}`);
    };
    const inspect = (element, name) => {
      const target = required(element, name);
      return {
        background: effectiveBackground(target, name),
        text: getComputedStyle(target).color,
      };
    };
    const inspectDivider = (element, side, name) => {
      const target = required(element, name);
      return {
        background: effectiveBackground(target, name),
        text: getComputedStyle(target)[`border${side}Color`],
      };
    };
    const route = document.querySelector('#modal-ruta');
    const junta = route?.querySelector('.route-junta-block');
    const gantt = junta?.querySelector('.route-gantt-scroll .gantt-table');
    const fieldControl = required(junta?.querySelector('.route-junta-fields .input'), 'un campo de Junta');
    return {
      page: inspect(route?.querySelector(':scope > .modal-content > .modal-body'), 'la página de Ruta'),
      section: inspect(route?.querySelector('.route-sheet-selector'), 'la sección de Ruta'),
      juntaHeader: inspect(junta?.querySelector('.route-junta-heading'), 'el encabezado de Junta'),
      juntaBody: inspect(junta?.querySelector('.route-junta-fields'), 'el cuerpo de Junta'),
      ganttHeader: inspect(gantt?.querySelector('thead tr:first-child'), 'el encabezado de Gantt'),
      ganttProcess: inspect(junta?.querySelector('.gantt-left-table tbody .gantt-col-process'), 'la superficie de procesos del Gantt'),
      ganttRail: inspect(route?.querySelector('.route-gantt-layout .route-gantt-left'), 'el riel izquierdo del Gantt'),
      ganttDay: inspect(gantt?.querySelector('tbody .gantt-col-day'), 'la superficie de días del Gantt'),
      ganttCell: inspect(gantt?.querySelector('tbody .gantt-cell-active, tbody .gantt-cell-empty'), 'las celdas de Gantt'),
      representativeContrast: {
        sectionHeading: inspect(route?.querySelector('.route-section-heading'), 'el título de sección de Ruta'),
        sheetControl: inspect(route?.querySelector('.route-sheet-controls select'), 'el selector de hoja de Ruta'),
        fieldLabel: inspect(junta?.querySelector('.route-junta-fields .label'), 'una etiqueta de Junta'),
        fieldControl: inspect(fieldControl, 'un campo de Junta'),
        fieldControlBorder: {
          background: effectiveBackground(junta?.querySelector('.route-junta-fields'), 'el cuerpo de Junta'),
          text: getComputedStyle(fieldControl).borderTopColor,
        },
        processText: inspect(junta?.querySelector('.gantt-left-table .route-process-name'), 'el texto de un proceso'),
        addWeekControl: inspect(junta?.querySelector('.route-gantt-right button[title^="Añadir"]'), 'el control para añadir semanas'),
        deleteWeekControl: inspect(junta?.querySelector('.route-gantt-right button[title^="Eliminar"]'), 'el control para eliminar semanas'),
        addProcessControl: inspect(junta?.querySelector('.route-add-process'), 'el control para añadir procesos'),
      },
      dividerContrast: {
        headerCell: inspectDivider(gantt?.querySelector('.gantt-day-header:not(:nth-child(5n + 1))'), 'Right', 'un divisor diario del encabezado'),
        emptyCell: inspectDivider(gantt?.querySelector('tbody .gantt-cell-empty'), 'Right', 'un divisor de celda vacía'),
        activeCell: inspectDivider(gantt?.querySelector('tbody .gantt-cell-active'), 'Right', 'un divisor de celda activa'),
        dateBoundary: inspectDivider(gantt?.querySelector('.gantt-week-subheader'), 'Left', 'un límite de grupo de fechas'),
        weekBoundary: inspectDivider(gantt?.querySelector('.gantt-week-header:not(.route-week-actions)'), 'Left', 'un límite de grupo semanal'),
        dayBoundary: inspectDivider(gantt?.querySelector('thead tr:nth-child(4) > :nth-child(5n + 1)'), 'Left', 'un límite semanal de días'),
        bodyBoundary: inspectDivider(gantt?.querySelector('tbody tr:has(.gantt-col-day) > :nth-child(5n + 1)'), 'Left', 'un límite semanal del cuerpo'),
      },
    };
  });
  const readRouteLayout = () => page.evaluate(() => {
    const required = (element, name) => {
      if (!element) throw new Error(`No se encontró ${name} para validar la estructura de Ruta de Procesos`);
      return element;
    };
    const px = value => Number.parseFloat(value) || 0;
    const within = (outer, inner, tolerance = 1) => (
      inner.left >= outer.left - tolerance
      && inner.top >= outer.top - tolerance
      && inner.right <= outer.right + tolerance
      && inner.bottom <= outer.bottom + tolerance
    );
    const gantt = required(document.querySelector('#modal-ruta .route-gantt-scroll .gantt-table'), 'la tabla Gantt');
    const trigger = required(gantt.querySelector('tbody .gantt-cell-trigger'), 'el disparador accesible de una celda Gantt');
    const triggers = [...gantt.querySelectorAll('tbody .gantt-cell-trigger')];
    const triggerCell = required(trigger.closest('td.gantt-col-day'), 'la celda del disparador Gantt');
    const dayCells = [...required(triggerCell.closest('tr'), 'la fila de celdas Gantt').querySelectorAll('td.gantt-col-day')];
    if (dayCells.length < 5) throw new Error('No hay una semana completa para validar los divisores del Gantt');
    const headerDayCells = [...gantt.querySelectorAll('thead tr:nth-child(4) > .gantt-col-day')];
    if (headerDayCells.length < dayCells.length) {
      throw new Error('No hay una fila completa de días en el encabezado para validar los límites semanales del Gantt');
    }
    const boundaryWidth = (left, right) => Math.max(
      px(getComputedStyle(left).borderRightWidth),
      right ? px(getComputedStyle(right).borderLeftWidth) : 0,
    );
    const cellDividers = [];
    for (let index = 0; index < dayCells.length; index += 1) {
      if (dayCells[index + 1]) cellDividers.push(boundaryWidth(dayCells[index], dayCells[index + 1]));
    }
    const weekBoundaries = [];
    for (let index = 0; index < headerDayCells.length; index += 1) {
      if ((index + 1) % 5 === 0 && headerDayCells[index].nextElementSibling) {
        weekBoundaries.push(boundaryWidth(headerDayCells[index], headerDayCells[index].nextElementSibling));
      }
    }
    const actionCell = required(document.querySelector('#modal-ruta .route-gantt-right'), 'el bloque de acciones de semanas');
    const addWeek = required(actionCell.querySelector('button[title^="Añadir"]'), 'el control para añadir semanas');
    const deleteWeek = required(actionCell.querySelector('button[title^="Eliminar"]'), 'el control para eliminar semanas');
    const actionRect = actionCell.getBoundingClientRect();
    const addRect = addWeek.getBoundingClientRect();
    const deleteRect = deleteWeek.getBoundingClientRect();
    const triggerMetrics = triggers.map(cellTrigger => {
      const cell = required(cellTrigger.closest('td.gantt-col-day'), 'la celda de un disparador Gantt');
      const cellRect = cell.getBoundingClientRect();
      const cellTriggerRect = cellTrigger.getBoundingClientRect();
      return {
        contained: within(cellRect, cellTriggerRect),
        fillsCell: cellTriggerRect.width >= cell.clientWidth - 1 && cellTriggerRect.height >= cell.clientHeight - 1,
        hasLabel: Boolean(cellTrigger.getAttribute('aria-label')?.trim()),
      };
    });
    const activeCell = required(gantt.querySelector('tbody .gantt-cell-active'), 'una celda Gantt activa');
    const activeTrigger = required(activeCell.querySelector('.gantt-cell-trigger'), 'el disparador de una celda Gantt activa');
    const activeLabel = activeTrigger.getAttribute('aria-label')?.trim() || '';
    const renderedEntries = [...activeTrigger.querySelectorAll('.gantt-cell-entry')].map(entry => {
      const rendered = entry.getAttribute('title')?.trim() || '';
      const separator = rendered.indexOf(': ');
      return {
        rendered,
        status: (separator < 0 ? rendered : rendered.slice(0, separator)).trim(),
        note: separator < 0 ? '' : rendered.slice(separator + 2).trim(),
      };
    });
    const tables = [...document.querySelectorAll('#modal-ruta .gantt-table')];
    const semantics = tables.map(table => {
      const processRows = [...table.querySelectorAll('tbody tr')].filter(row => row.querySelector('.route-process-name'));
      const dateWeekGroups = [...table.querySelectorAll('.gantt-week-subheader, .gantt-week-header:not(.route-week-actions)')];
      const dayHeaders = [...table.querySelectorAll('.gantt-day-header')];
      return {
        processRows: processRows.length,
        dateWeekGroups: dateWeekGroups.length,
        dayHeaders: dayHeaders.length,
        processRowsScoped: processRows.every(row => row.querySelector('th.gantt-col-process[scope="row"]')),
        dateWeekGroupsScoped: dateWeekGroups.every(header => header.matches('th[scope="colgroup"]')),
        dayHeadersScoped: dayHeaders.every(header => header.matches('th[scope="col"]')),
      };
    });
    return {
      minimumCellDivider: Math.min(...cellDividers),
      minimumWeekBoundary: Math.min(...weekBoundaries),
      weekActionsStacked: addRect.top < deleteRect.top && addRect.bottom <= deleteRect.top + 1,
      weekActionsContained: within(actionRect, addRect) && within(actionRect, deleteRect),
      triggerCount: triggerMetrics.length,
      triggersHaveLabels: triggerMetrics.every(metric => metric.hasLabel),
      triggersContained: triggerMetrics.every(metric => metric.contained),
      triggersFillCells: triggerMetrics.every(metric => metric.fillsCell),
      activeLabel,
      renderedEntries,
      activeLabelIncludesRenderedEntries: renderedEntries.length > 0 && renderedEntries.every(entry => (
        entry.status && activeLabel.includes(entry.status) && (!entry.note || activeLabel.includes(entry.note))
      )),
      semantics,
    };
  });
  const readRouteScrollState = () => page.evaluate(() => ({
    windowX: window.scrollX,
    windowY: window.scrollY,
    routeContainers: ['#modal-ruta', '#ruta-contenido'].map(selector => {
      const element = document.querySelector(selector);
      return { left: element?.scrollLeft || 0, top: element?.scrollTop || 0 };
    }),
    boards: [...document.querySelectorAll('#modal-ruta .route-gantt-scroll')].map(scroll => ({
      left: scroll.scrollLeft,
      top: scroll.scrollTop,
    })),
  }));
  const restoreRouteScrollState = async state => {
    if (!state) return;
    await page.evaluate(saved => {
      window.scrollTo(saved.windowX, saved.windowY);
      ['#modal-ruta', '#ruta-contenido'].forEach((selector, index) => {
        const element = document.querySelector(selector);
        if (!element || !saved.routeContainers[index]) return;
        element.scrollLeft = saved.routeContainers[index].left;
        element.scrollTop = saved.routeContainers[index].top;
      });
      [...document.querySelectorAll('#modal-ruta .route-gantt-scroll')].forEach((scroll, index) => {
        if (!saved.boards[index]) return;
        scroll.scrollLeft = saved.boards[index].left;
        scroll.scrollTop = saved.boards[index].top;
      });
    }, state);
    await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
  };
  const validateRouteTriggerFocus = async themeName => {
    const readFocusPaint = () => page.evaluate(() => {
      const trigger = document.querySelector('#modal-ruta .gantt-cell-trigger');
      if (!trigger) throw new Error('No se encontró el disparador de celda Gantt para validar el foco');
      let current = trigger;
      let background;
      while (current) {
        const color = getComputedStyle(current).backgroundColor;
        const channels = color.match(/[\d.]+/g)?.map(Number) || [];
        if (channels.length < 4 || channels[3] > 0.01) {
          background = color;
          break;
        }
        current = current.parentElement;
      }
      const style = getComputedStyle(trigger);
      return {
        active: document.activeElement === trigger,
        background,
        outlineColor: style.outlineColor,
        outlineStyle: style.outlineStyle,
        outlineWidth: Number.parseFloat(style.outlineWidth) || 0,
        boxShadow: style.boxShadow,
        borderColor: style.borderTopColor,
        borderWidth: Number.parseFloat(style.borderTopWidth) || 0,
      };
    });
    const before = await readFocusPaint();
    const prepared = await page.evaluate(() => {
      const trigger = document.querySelector('#modal-ruta .gantt-cell-trigger');
      if (!trigger) return false;
      const focusable = [...document.querySelectorAll('#modal-ruta button, #modal-ruta input, #modal-ruta select, #modal-ruta textarea, #modal-ruta [tabindex]:not([tabindex="-1"])')]
        .filter(element => !element.disabled && element.tabIndex >= 0 && getComputedStyle(element).display !== 'none' && getComputedStyle(element).visibility !== 'hidden');
      const index = focusable.indexOf(trigger);
      if (index <= 0) return false;
      focusable[index - 1].focus();
      return document.activeElement === focusable[index - 1];
    });
    if (!prepared) throw new Error(`No se pudo preparar la navegación por teclado al Gantt en tema ${themeName}`);
    await page.keyboard.press('Tab');
    await page.waitForFunction(() => document.activeElement?.classList.contains('gantt-cell-trigger'));
    const focused = await readFocusPaint();
    await page.evaluate(() => document.activeElement?.blur());
    if (!focused.active) throw new Error(`El disparador de celda Gantt no recibió foco de teclado en tema ${themeName}`);
    const outlineVisible = focused.outlineStyle !== 'none'
      && focused.outlineWidth >= 2
      && contrastRatio(focused.outlineColor, focused.background) + 0.05 >= 3;
    const shadowVisible = focused.boxShadow !== 'none' && focused.boxShadow !== before.boxShadow;
    const borderVisible = focused.borderWidth >= 2
      && focused.borderColor !== before.borderColor
      && contrastRatio(focused.borderColor, focused.background) + 0.05 >= 3;
    if (!outlineVisible && !shadowVisible && !borderVisible) {
      throw new Error(`El disparador de celda Gantt no muestra un indicador de foco visible en tema ${themeName}`);
    }
  };
  const validateRouteProcessDeleteInteraction = async themeName => {
    const readMetrics = () => page.evaluate(() => {
      const required = (element, name) => {
        if (!element) throw new Error(`No se encontró ${name} para validar Eliminar proceso`);
        return element;
      };
      const bounds = element => {
        const rect = element.getBoundingClientRect();
        return { left: rect.left, right: rect.right, top: rect.top, bottom: rect.bottom, width: rect.width, height: rect.height };
      };
      const effectiveBackground = element => {
        let current = element;
        while (current) {
          const color = getComputedStyle(current).backgroundColor;
          const channels = color.match(/[\d.]+/g)?.map(Number) || [];
          if (channels.length < 4 || channels[3] > 0.01) return color;
          current = current.parentElement;
        }
        throw new Error('No se encontró un fondo visible para Eliminar proceso');
      };
      const button = required(document.querySelector('#modal-ruta .route-process-delete'), 'el botón Eliminar proceso');
      const cell = required(button.closest('.gantt-col-process'), 'la celda de proceso');
      const row = required(cell.closest('tr'), 'la fila de proceso');
      const name = required(cell.querySelector('.route-process-name'), 'el texto del proceso');
      const style = getComputedStyle(button);
      const buttonRect = bounds(button);
      return {
        active: document.activeElement === button,
        row: bounds(row),
        cell: bounds(cell),
        name: bounds(name),
        button: buttonRect,
        visible: style.display !== 'none' && style.visibility !== 'hidden'
          && Number.parseFloat(style.opacity) > 0.01 && buttonRect.width > 0 && buttonRect.height > 0,
        background: effectiveBackground(button),
        cellBackground: effectiveBackground(cell),
        outlineColor: style.outlineColor,
        outlineStyle: style.outlineStyle,
        outlineWidth: Number.parseFloat(style.outlineWidth) || 0,
        boxShadow: style.boxShadow,
        borderColor: style.borderTopColor,
        borderWidth: Number.parseFloat(style.borderTopWidth) || 0,
      };
    });
    const assertLayout = (metrics, state, baselineHeight) => {
      const withinCell = metrics.button.left >= metrics.cell.left - 1
        && metrics.button.top >= metrics.cell.top - 1
        && metrics.button.right <= metrics.cell.right + 1
        && metrics.button.bottom <= metrics.cell.bottom + 1;
      const verticallyBeside = Math.min(metrics.button.bottom, metrics.name.bottom)
        > Math.max(metrics.button.top, metrics.name.top) + 1;
      const rightWithoutOverlap = metrics.button.left >= metrics.name.right - 5;
      if (!metrics.visible) throw new Error(`Eliminar proceso no es visible con ${state} en tema ${themeName}`);
      if (Math.abs(metrics.row.height - baselineHeight) > 1) {
        throw new Error(`Mostrar Eliminar proceso con ${state} cambió la altura de la fila en tema ${themeName}: ${baselineHeight}px / ${metrics.row.height}px`);
      }
      if (!withinCell) throw new Error(`Eliminar proceso queda fuera de la celda de proceso con ${state} en tema ${themeName}`);
      if (!verticallyBeside || !rightWithoutOverlap) {
        throw new Error(`Eliminar proceso no queda horizontalmente a la derecha y sin solapar el texto con ${state} en tema ${themeName}`);
      }
    };

    await page.mouse.move(0, 0);
    await page.evaluate(() => {
      document.activeElement?.blur();
      return new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));
    });
    const before = await readMetrics();
    const processCell = page.locator('#modal-ruta .gantt-table tbody .gantt-col-process').first();
    await processCell.hover();
    await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
    const hovered = await readMetrics();
    assertLayout(hovered, 'hover', before.row.height);

    await page.mouse.move(0, 0);
    const prepared = await page.evaluate(() => {
      const target = document.querySelector('#modal-ruta .route-process-delete');
      if (!target) return false;
      const focusable = [...document.querySelectorAll('#modal-ruta button, #modal-ruta input, #modal-ruta select, #modal-ruta textarea, #modal-ruta [tabindex]:not([tabindex="-1"])')]
        .filter(element => !element.disabled && element.tabIndex >= 0 && getComputedStyle(element).display !== 'none' && getComputedStyle(element).visibility !== 'hidden');
      const index = focusable.indexOf(target);
      if (index <= 0) return false;
      focusable[index - 1].focus();
      return document.activeElement === focusable[index - 1];
    });
    if (!prepared) throw new Error(`No se pudo preparar la navegación por teclado a Eliminar proceso en tema ${themeName}`);
    await page.keyboard.press('Tab');
    await page.waitForFunction(() => document.activeElement?.classList.contains('route-process-delete'));
    const focused = await readMetrics();
    assertLayout(focused, 'foco', before.row.height);
    if (!focused.active) throw new Error(`Eliminar proceso no recibió foco de teclado en tema ${themeName}`);
    const outlineVisible = focused.outlineStyle !== 'none'
      && focused.outlineWidth >= 2
      && contrastRatio(focused.outlineColor, focused.cellBackground) + 0.05 >= 3;
    const shadowVisible = focused.boxShadow !== 'none' && focused.boxShadow !== before.boxShadow;
    const borderVisible = focused.borderWidth >= 2
      && focused.borderColor !== before.borderColor
      && contrastRatio(focused.borderColor, focused.background) + 0.05 >= 3;
    if (!outlineVisible && !shadowVisible && !borderVisible) {
      throw new Error(`Eliminar proceso no muestra un indicador de foco visible en tema ${themeName}`);
    }
    await page.evaluate(() => document.activeElement?.blur());
  };
  const validateRouteFixedColumns = async themeName => {
    const scrollState = await readRouteScrollState();
    let previousRails = null;
    try {
      for (const [position, fraction] of [['inicio', 0], ['medio', 0.5], ['final', 1]]) {
        const scrollable = await page.evaluate(ratio => {
          const boards = [...document.querySelectorAll('#modal-ruta .route-gantt-scroll')];
          return boards.map(scroll => {
            const maximum = scroll.scrollWidth - scroll.clientWidth;
            scroll.scrollLeft = Math.round(maximum * ratio);
            return maximum;
          });
        }, fraction);
        if (scrollable.length === 0 || scrollable.some(maximum => maximum <= 1)) {
          throw new Error(`No hay desplazamiento horizontal suficiente para validar las columnas fijas en tema ${themeName}`);
        }
        await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
        const rails = await page.evaluate(() => {
          const rect = element => {
            const bounds = element.getBoundingClientRect();
            return { left: bounds.left, right: bounds.right, top: bounds.top, bottom: bounds.bottom, width: bounds.width };
          };
          return [...document.querySelectorAll('#modal-ruta .route-gantt-layout')].map(layout => {
            const left = layout.querySelector('.route-gantt-left');
            const scroll = layout.querySelector('.route-gantt-scroll');
            const right = layout.querySelector('.route-gantt-right');
            if (!left || !scroll || !right) return null;
            const layoutRect = rect(layout);
            const leftRect = rect(left);
            const scrollRect = rect(scroll);
            const rightRect = rect(right);
            return {
              leftAlignedLeft: Math.abs(leftRect.left - layoutRect.left) <= 2,
              rightAlignedRight: Math.abs(rightRect.right - layoutRect.right) <= 2,
              scrollBetween: leftRect.right <= scrollRect.left + 2 && scrollRect.right <= rightRect.left + 2,
              scrollHorizontallyScrollable: ['auto', 'scroll'].includes(getComputedStyle(scroll).overflowX)
                && scroll.scrollWidth > scroll.clientWidth + 1,
              left: leftRect,
              right: rightRect,
            };
          });
        });
        if (rails.some(rail => !rail)) {
          throw new Error(`No se encontró el layout completo de columnas fijas en tema ${themeName}`);
        }
        if (rails.some(rail => (
          !rail.leftAlignedLeft || !rail.rightAlignedRight || !rail.scrollBetween || !rail.scrollHorizontallyScrollable
        ))) {
          throw new Error(`Las columnas fijas no quedan alineadas con el layout en ${position}, tema ${themeName}`);
        }
        if (previousRails) {
          const sameRect = (left, right) => (
            Math.abs(left.left - right.left) <= 1
            && Math.abs(left.top - right.top) <= 1
            && Math.abs(left.right - right.right) <= 1
            && Math.abs(left.bottom - right.bottom) <= 1
          );
          const leftFixed = rails.every((rail, index) => sameRect(rail.left, previousRails[index].left));
          const rightFixed = rails.every((rail, index) => sameRect(rail.right, previousRails[index].right));
          if (!leftFixed || !rightFixed) {
            throw new Error(`Las columnas fijas se mueven al desplazar el Gantt en ${position}, tema ${themeName}`);
          }
        }
        previousRails = rails;
      }
    } finally {
      await restoreRouteScrollState(scrollState);
    }
  };
  const validateMobileRouteWeekActions = async () => {
    const desktopViewport = page.viewportSize();
    const scrollState = await readRouteScrollState();
    try {
      await page.setViewportSize({ width: 390, height: 844 });
      await page.mouse.move(0, 0);
      await page.evaluate(() => {
        document.activeElement?.blur();
        const processCell = document.querySelector('#modal-ruta .gantt-left-table tbody .gantt-col-process');
        const scroll = document.querySelector('#modal-ruta .route-gantt-scroll');
        processCell?.scrollIntoView({ block: 'center', inline: 'start' });
        if (scroll) scroll.scrollLeft = 0;
      });
      await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
      const coarseProcessAction = await page.evaluate(() => {
        const button = document.querySelector('#modal-ruta .route-process-delete');
        const cell = button?.closest('.gantt-col-process');
        const name = cell?.querySelector('.route-process-name');
        if (!button || !cell || !name) return null;
        const style = getComputedStyle(button);
        const buttonRect = button.getBoundingClientRect();
        const cellRect = cell.getBoundingClientRect();
        const nameRect = name.getBoundingClientRect();
        return {
          visibleWithoutHover: style.display !== 'none' && style.visibility !== 'hidden'
            && Number.parseFloat(style.opacity) > 0.01 && buttonRect.width > 0 && buttonRect.height > 0,
          contained: buttonRect.left >= cellRect.left - 1 && buttonRect.top >= cellRect.top - 1
            && buttonRect.right <= cellRect.right + 1 && buttonRect.bottom <= cellRect.bottom + 1,
          rightWithoutOverlap: buttonRect.left >= nameRect.right - 5,
          usableTarget: buttonRect.width >= 24 && buttonRect.height >= 24,
        };
      });
      if (!coarseProcessAction.visibleWithoutHover) throw new Error('Eliminar proceso no permanece visible sin hover para un puntero grueso en Ruta móvil');
      if (!coarseProcessAction.contained || !coarseProcessAction.rightWithoutOverlap) {
        throw new Error('Eliminar proceso no permanece contenido y separado del texto en Ruta móvil');
      }
      if (!coarseProcessAction.usableTarget) throw new Error('Eliminar proceso no conserva un área táctil mínima de 24px en Ruta móvil');

      await page.evaluate(() => {
        const actions = document.querySelector('#modal-ruta .route-gantt-right');
        if (!actions) return;
        actions.scrollIntoView({ block: 'center', inline: 'end' });
        const scroll = document.querySelector('#modal-ruta .route-gantt-scroll');
        if (scroll) scroll.scrollLeft = scroll.scrollWidth - scroll.clientWidth;
      });
      await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
      const mobile = await page.evaluate(() => {
        const scroll = document.querySelector('#modal-ruta .route-gantt-scroll');
        const actionCell = document.querySelector('#modal-ruta .route-gantt-right');
        const addWeek = actionCell?.querySelector('button[title^="Añadir"]');
        const deleteWeek = actionCell?.querySelector('button[title^="Eliminar"]');
        if (!scroll || !actionCell || !addWeek || !deleteWeek) return null;
        const cellRect = actionCell.getBoundingClientRect();
        const addRect = addWeek.getBoundingClientRect();
        const deleteRect = deleteWeek.getBoundingClientRect();
        const within = (outer, inner, tolerance = 1) => (
          inner.left >= outer.left - tolerance
          && inner.top >= outer.top - tolerance
          && inner.right <= outer.right + tolerance
          && inner.bottom <= outer.bottom + tolerance
        );
        return {
          horizontallyScrollable: ['auto', 'scroll'].includes(getComputedStyle(scroll).overflowX) && scroll.scrollWidth > scroll.clientWidth + 1,
          actionsVisibleInViewport: cellRect.left >= -1 && cellRect.right <= window.innerWidth + 1,
          actionsStacked: addRect.top < deleteRect.top && addRect.bottom <= deleteRect.top + 1,
          actionsContained: within(cellRect, addRect) && within(cellRect, deleteRect),
          controlsUsable: [addRect, deleteRect].every(rect => (
            rect.width >= 24 && rect.height >= 24 && rect.top >= 0 && rect.bottom <= window.innerHeight
          )),
        };
      });
      if (!mobile?.horizontallyScrollable) throw new Error('El Gantt no conserva desplazamiento horizontal en el viewport móvil');
      if (!mobile.actionsVisibleInViewport || !mobile.actionsContained) throw new Error('Las acciones de semanas quedan recortadas o fuera del viewport móvil');
      if (!mobile.actionsStacked) throw new Error('Las acciones de semanas no permanecen apiladas verticalmente en el Gantt móvil');
      if (!mobile.controlsUsable) throw new Error('Las acciones de semanas no conservan un área utilizable en el viewport móvil');
    } finally {
      if (desktopViewport) await page.setViewportSize(desktopViewport);
      await restoreRouteScrollState(scrollState);
    }
  };

  const originalTheme = await page.evaluate(() => document.body.dataset.theme || localStorage.getItem('baseaccess_theme'));
  let routeScrollState;
  try {
    await setTheme('light');
    const light = await readTheme();
    for (const [layer, color] of [['tabla', light.table], ['contenedor', light.container], ['filas', light.row]]) {
      if (parseColor(color).every(channel => channel >= 252)) {
        throw new Error(`El fondo de ${layer} es blanco puro en tema claro: ${color}`);
      }
    }
    assertDistinct('claro', [['encabezado', light.header], ['filas', light.row], ['página', light.page]]);
    if (colorDistance(light.primaryButton, light.secondaryButton) < 8) {
      throw new Error(`Los botones primario y secundario no se distinguen en tema claro: ${light.primaryButton} / ${light.secondaryButton}`);
    }
    const lightErrors = await readLightErrorTheme();
    assertContrast('claro', [
      ['texto normal de tabla', light.contrast.normalText],
      ['icono de edición', light.contrast.editIcon, 3.0],
      ['icono de estado fijado', light.contrast.pinIcon, 3.0],
      ...(light.contrast.amberNumeric ? [['texto numérico ámbar', light.contrast.amberNumeric]] : []),
      ...(light.contrast.tealNumeric ? [['texto numérico teal', light.contrast.tealNumeric]] : []),
      ['texto de error del diálogo', lightErrors.appDialog],
      ['texto de error del historial', lightErrors.history],
    ]);

    await setTheme('dark');
    const dark = await readTheme();
    for (const [layer, color] of [['página', dark.page], ['superficie', dark.container], ['tabla', dark.table]]) {
      if (luminance(color) < 0.01) throw new Error(`El fondo de ${layer} es casi negro en tema oscuro: ${color}`);
    }
    assertDistinct('oscuro', [['página', dark.page], ['superficie', dark.container], ['tabla', dark.table]]);
    if (colorDistance(dark.primaryButton, dark.secondaryButton) < 8) {
      throw new Error(`Los botones primario y secundario no se distinguen en tema oscuro: ${dark.primaryButton} / ${dark.secondaryButton}`);
    }
    assertContrast('oscuro', [
      ['texto normal de tabla', dark.contrast.normalText],
      ['icono de edición', dark.contrast.editIcon, 3.0],
      ['icono de estado fijado', dark.contrast.pinIcon, 3.0],
      ...(dark.contrast.amberNumeric ? [['texto numérico ámbar', dark.contrast.amberNumeric]] : []),
      ...(dark.contrast.tealNumeric ? [['texto numérico teal', dark.contrast.tealNumeric]] : []),
    ]);

    const formResponse = page.waitForResponse(response => response.url().includes('/api/cargar-expediente') && response.ok());
    await page.locator('button[title="Editar"]').first().click();
    await formResponse;
    await ensureNormalFormLayout(page);
    await page.waitForSelector('#form-expediente [data-fieldset="general"] legend');
    await page.waitForFunction(() => window.Alpine.store('modals').tiene('form-modal'));
    try {
      await validateFormHistory(page);
      for (const [theme, themeName] of [['light', 'claro'], ['dark', 'oscuro']]) {
        await setTheme(theme);
        assertContrast(themeName, [['leyenda de Información General', await readGeneralFormLegend()]]);
      }
    } finally {
      await page.evaluate(() => window.cerrarFormularioSeguro());
      await page.waitForFunction(() => !window.Alpine.store('modals').tiene('form-modal'));
    }

    const routeResponse = page.waitForResponse(response => response.url().includes('/api/ruta-procesos') && response.ok());
    await page.locator('button[title="Ruta de Procesos"]').click();
    await routeResponse;
    await page.waitForSelector('#gantt-chart-container .junta-block');
    await page.waitForSelector('.gantt-cell-active');
    await page.waitForFunction(() => window.Alpine.store('modals').tiene('modal-ruta'));
    routeScrollState = await readRouteScrollState();

    for (const [theme, themeName] of [['light', 'claro'], ['dark', 'oscuro']]) {
      await setTheme(theme);
      const routeTheme = await readRouteTheme();
      const { representativeContrast, dividerContrast, ...routeLayers } = routeTheme;
      for (const [layer, colors] of Object.entries(routeLayers)) {
        if (theme === 'light' && parseColor(colors.background).every(channel => channel >= 252)) {
          throw new Error(`El fondo de ${layer} en Ruta es blanco puro en tema ${themeName}: ${colors.background}`);
        }
        if (theme === 'dark' && luminance(colors.background) < 0.01) {
          throw new Error(`El fondo de ${layer} en Ruta es casi negro en tema ${themeName}: ${colors.background}`);
        }
      }
      assertDistinct(`${themeName} de Ruta`, [['página', routeTheme.page.background], ['sección', routeTheme.section.background]]);
      assertDistinct(`${themeName} de Ruta`, [['encabezado de Junta', routeTheme.juntaHeader.background], ['cuerpo de Junta', routeTheme.juntaBody.background]]);
      assertDistinct(`${themeName} de Ruta`, [['encabezado de Gantt', routeTheme.ganttHeader.background], ['celdas de Gantt', routeTheme.ganttCell.background]]);
      assertDistinct(`${themeName} del Gantt`, [
        ['procesos', routeTheme.ganttProcess.background],
        ['encabezado', routeTheme.ganttHeader.background],
      ]);
      assertDistinct(`${themeName} del Gantt`, [
        ['días', routeTheme.ganttDay.background],
        ['encabezado', routeTheme.ganttHeader.background],
      ]);
      assertDistinct(`${themeName} del Gantt`, [
        ['rieles fijos', routeTheme.ganttRail.background],
        ['días', routeTheme.ganttDay.background],
      ]);
      if (theme === 'dark') {
        assertDarkerThanLegacy([
          ['procesos del Gantt', routeTheme.ganttProcess.background, 'rgb(83, 96, 109)'],
          ['días del Gantt', routeTheme.ganttDay.background, 'rgb(65, 77, 88)'],
          ['encabezado del Gantt', routeTheme.ganttHeader.background, 'rgb(91, 104, 117)'],
        ]);
        assertGanttTextContrast([
          ['procesos', routeTheme.ganttProcess],
          ['días', routeTheme.ganttDay],
          ['encabezado', routeTheme.ganttHeader],
        ]);
      }
      assertContrast(themeName, [
        ...Object.entries(routeLayers),
        ...Object.entries(representativeContrast).map(([layer, colors]) => [layer, colors, layer === 'fieldControlBorder' ? 3.0 : 4.5]),
      ]);
      assertDividerContrast(themeName, Object.entries(dividerContrast));
      const routeLayout = await readRouteLayout();
      if (routeLayout.minimumCellDivider < 2) {
        throw new Error(`Los divisores de celdas Gantt miden menos de 2px en tema ${themeName}: ${routeLayout.minimumCellDivider}px`);
      }
      if (routeLayout.minimumWeekBoundary < 3) {
        throw new Error(`Los límites semanales del Gantt miden menos de 3px en tema ${themeName}: ${routeLayout.minimumWeekBoundary}px`);
      }
      if (!routeLayout.weekActionsStacked || !routeLayout.weekActionsContained) {
        throw new Error(`Las acciones de semanas no están apiladas y contenidas en su celda en tema ${themeName}`);
      }
      if (routeLayout.triggerCount === 0 || !routeLayout.triggersHaveLabels) {
        throw new Error(`Los disparadores de celdas Gantt no tienen aria-label en tema ${themeName}`);
      }
      if (!routeLayout.triggersContained || !routeLayout.triggersFillCells) {
        throw new Error(`Los disparadores accesibles de celdas Gantt no ocupan toda su celda en tema ${themeName}`);
      }
      if (!routeLayout.activeLabelIncludesRenderedEntries) {
        const rendered = routeLayout.renderedEntries.map(entry => entry.rendered).join(', ');
        throw new Error(`El aria-label de la celda Gantt activa no incluye su estado y nota en tema ${themeName}: ${routeLayout.activeLabel} / ${rendered}`);
      }
      if (routeLayout.semantics.length === 0
        || !routeLayout.semantics.some(table => table.processRows > 0 && table.processRowsScoped)
        || !routeLayout.semantics.some(table => table.dateWeekGroups > 0 && table.dateWeekGroupsScoped)
        || !routeLayout.semantics.some(table => table.dayHeaders > 0 && table.dayHeadersScoped)) {
        throw new Error(`Las tablas Gantt no usan scope correcto para procesos, grupos de fecha/semana y días en tema ${themeName}`);
      }
      await validateRouteTriggerFocus(themeName);
      await validateRouteProcessDeleteInteraction(themeName);
      await validateRouteFixedColumns(themeName);
    }
    await validateMobileRouteWeekActions();
    await validateRutaFunctional(page, setTheme);
    await validateRegresiones2026(page, setTheme);
  } finally {
    try {
      if (await page.evaluate(() => window.Alpine?.store('modals')?.tiene('modal-ruta'))) {
        await restoreRouteScrollState(routeScrollState);
        await page.locator('button[title="Cerrar Ruta de Procesos"]').click();
        await page.waitForFunction(() => !window.Alpine.store('modals').tiene('modal-ruta'));
      }
    } finally {
      await setTheme(originalTheme);
    }
  }
}

async function validateRutaFunctional(page, setTheme) {
  const waitForHtmxReload = () => page.waitForFunction(() => document.querySelectorAll('.htmx-request').length === 0);
  await page.evaluate(() => {
    const store = window.Alpine?.store('toast');
    if (!store) throw new Error('No se encontró el store de toast para capturar notificaciones');
    if (!store.__smokePatched) {
      const original = store.mostrar.bind(store);
      store.mostrar = (msg, tipo) => {
        (window.__smokeToasts = window.__smokeToasts || []).push({ msg, tipo });
        return original(msg, tipo);
      };
      store.__smokePatched = true;
    }
    window.__smokeToasts = [];
  });
  const lastToast = () => page.evaluate(() => {
    const captured = window.__smokeToasts || [];
    return captured[captured.length - 1] || null;
  });
  const waitForToast = async (expected, tipo = 'success') => {
    const deadline = Date.now() + 5_000;
    let last = null;
    while (Date.now() < deadline) {
      last = await lastToast();
      if (last && last.tipo === tipo && String(last.msg).includes(expected)) return last;
      await page.waitForTimeout(100);
    }
    throw new Error(`No apareció el toast de ${tipo} esperado: "${expected}". Último toast visto: ${JSON.stringify(last)}`);
  };

  const juntaBlock = page.locator('.route-junta-block').first();
  const juntaId = await juntaBlock.evaluate(element => element.dataset.juntaId);
  if (!juntaId) throw new Error('No se encontró una junta para validar las acciones funcionales de Ruta de Procesos');
  const gantt = page.locator(`.gantt-table[data-junta="${juntaId}"]`);

  // 1. Selección múltiple: aplicar una leyenda a celdas vacías.
  const initialActiveCount = await gantt.locator('td.gantt-col-day.gantt-cell-active').count();
  await page.locator(`.route-multi-toolbar[data-junta="${juntaId}"] .route-multi-toggle`).click();
  await page.waitForFunction(juntaId => (
    !document.querySelector(`.route-multi-extras[data-junta="${juntaId}"]`)?.classList.contains('hidden')
  ), juntaId);
  const legendValues = await page.locator(`#route-multi-leyenda-${juntaId} option`).evaluateAll(options => options.map(option => option.value));
  if (legendValues.length < 2) throw new Error('No hay leyendas disponibles para validar la selección múltiple');
  await page.selectOption(`#route-multi-leyenda-${juntaId}`, legendValues[legendValues.length - 1]);
  const selectedCells = await page.evaluate(juntaId => {
    const table = document.querySelector(`.gantt-table[data-junta="${juntaId}"]`);
    const triggers = [...table.querySelectorAll('td.gantt-col-day:not(.gantt-cell-active) .gantt-cell-trigger')];
    const picked = triggers.slice(0, 3);
    picked.forEach(trigger => trigger.click());
    return picked.map(trigger => {
      const cell = trigger.closest('td');
      return { proc: cell.dataset.proc, fecha: cell.dataset.fecha };
    });
  }, juntaId);
  if (selectedCells.length !== 3) throw new Error('No hay celdas vacías suficientes para validar la selección múltiple');
  const multiInfo = (await page.locator(`#route-multi-info-${juntaId}`).textContent()).trim();
  if (multiInfo !== '3 días') throw new Error(`La selección múltiple no contó los días: "${multiInfo}"`);
  if (await page.locator(`#route-multi-aplicar-${juntaId}`).isDisabled()) throw new Error('El botón Aplicar quedó deshabilitado con días seleccionados');
  const applyPost = page.waitForResponse(response => response.url().includes('/api/ruta-procesos-cronograma-guardar-multi') && response.ok());
  const applyReload = page.waitForResponse(response => response.url().includes('/api/ruta-procesos?hoja=') && response.ok());
  await page.locator(`#route-multi-aplicar-${juntaId}`).click();
  await applyPost;
  await applyReload;
  await waitForHtmxReload();
  await waitForToast('Leyenda(s) aplicada(s) a 3 día(s)');
  await page.waitForFunction(cells => cells.every(({ proc, fecha }) => (
    document.querySelector(`td[data-proc="${proc}"][data-fecha="${fecha}"]`)?.classList.contains('gantt-cell-active')
  )), selectedCells);
  const warningSeen = await page.evaluate(() => {
    const dialog = document.getElementById('app-dialog');
    const dialogMessage = dialog && !dialog.classList.contains('hidden') ? (document.getElementById('app-dialog-message')?.textContent || '') : '';
    return (window.__smokeToasts || []).some(toast => String(toast.msg).includes('Selecciona una leyenda y al menos un día')) || dialogMessage.includes('Selecciona una leyenda y al menos un día');
  });
  if (warningSeen) throw new Error('Apareció la advertencia de selección inválida al aplicar leyendas');

  // 2. Limpiar múltiple: quitar la leyenda recién aplicada de las mismas celdas.
  const reselected = await page.evaluate(cells => {
    const picked = [];
    cells.forEach(({ proc, fecha }) => {
      const trigger = document.querySelector(`td[data-proc="${proc}"][data-fecha="${fecha}"] .gantt-cell-trigger`);
      if (trigger) {
        trigger.click();
        picked.push(1);
      }
    });
    return picked.length;
  }, selectedCells);
  if (reselected !== 3) throw new Error('No se pudieron re-seleccionar las celdas para limpiar');
  const clearPost = page.waitForResponse(response => response.url().includes('/api/ruta-procesos-cronograma-eliminar-multi') && response.ok());
  const clearReload = page.waitForResponse(response => response.url().includes('/api/ruta-procesos?hoja=') && response.ok());
  await page.locator(`#route-multi-limpiar-${juntaId}`).click();
  await clearPost;
  await clearReload;
  await waitForHtmxReload();
  await waitForToast('Leyendas limpiadas en 3 día(s)');
  await page.waitForFunction(cells => cells.every(({ proc, fecha }) => (
    document.querySelector(`td[data-proc="${proc}"][data-fecha="${fecha}"]`)?.classList.contains('gantt-cell-empty')
  )), selectedCells);
  const activeCountAfterClear = await gantt.locator('td.gantt-col-day.gantt-cell-active').count();
  if (activeCountAfterClear !== initialActiveCount) {
    throw new Error(`Limpiar leyendas no devolvió las celdas al estado inicial: ${initialActiveCount} → ${activeCountAfterClear} activas`);
  }

  // 3. Eliminar semanas: modal, checkbox, confirmación y deshacer.
  const weekHeaders = `.gantt-table[data-junta="${juntaId}"] .gantt-week-header:not(.route-week-actions)`;
  const weekCountBefore = await gantt.locator('.gantt-week-header:not(.route-week-actions)').count();
  if (weekCountBefore < 2) throw new Error('No hay semanas suficientes para validar la eliminación de semanas');
  await page.locator(`.route-junta-block[data-junta-id="${juntaId}"] .route-gantt-right button[title^="Eliminar"]`).click();
  await page.waitForFunction(() => !document.getElementById('eliminar-semanas-modal').classList.contains('hidden'));
  const weekChecks = await page.locator('#eliminar-semanas-modal .sem-chk').count();
  if (weekChecks !== weekCountBefore) throw new Error(`El modal de eliminar semanas no lista todas las semanas: ${weekChecks}/${weekCountBefore}`);
  await page.locator('#eliminar-semanas-modal .sem-chk').first().check();
  const deletePost = page.waitForResponse(response => response.url().includes('/api/ruta-procesos-semana-eliminar') && response.ok());
  const deleteReload = page.waitForResponse(response => response.url().includes('/api/ruta-procesos?hoja=') && response.ok());
  await page.locator('#eliminar-semanas-modal .modal-panel-footer .btn-danger').click();
  await page.locator('#app-dialog').waitFor({ state: 'visible' });
  await page.locator('#app-dialog-confirm').click();
  await deletePost;
  await deleteReload;
  await waitForHtmxReload();
  await waitForToast('Semana(s) eliminada(s)');
  await page.waitForFunction(({ weekHeaders, expected }) => (
    document.querySelectorAll(weekHeaders).length === expected
  ), { weekHeaders, expected: weekCountBefore - 1 });
  const undoPost = page.waitForResponse(response => response.url().includes('/api/ruta-procesos-undo') && response.ok());
  const undoReload = page.waitForResponse(response => response.url().includes('/api/ruta-procesos?hoja=') && response.ok());
  await page.locator('#btn-ruta-undo').click();
  await undoPost;
  await undoReload;
  await waitForHtmxReload();
  await page.locator(`.route-junta-block[data-junta-id="${juntaId}"] .route-gantt-right button[title^="Eliminar"]`).click();
  await page.waitForFunction(() => !document.getElementById('eliminar-semanas-modal').classList.contains('hidden'));
  const weekChecksRestored = await page.locator('#eliminar-semanas-modal .sem-chk').count();
  if (weekChecksRestored !== weekCountBefore) throw new Error(`El Undo no restauró las semanas eliminadas: ${weekChecksRestored}/${weekCountBefore}`);
  await page.locator('#eliminar-semanas-modal .modal-panel-footer .btn-secondary').click();
  await page.waitForFunction(() => document.getElementById('eliminar-semanas-modal').classList.contains('hidden'));

  // 4. Hover por celda: la celda se resalta y la fila permanece sin cambio de fondo.
  for (const [theme, themeName] of [['light', 'claro'], ['dark', 'oscuro']]) {
    await setTheme(theme);
    const expectedSelected = await page.evaluate(() => {
      const value = getComputedStyle(document.getElementById('modal-ruta')).getPropertyValue('--app-selected').trim();
      const hex = value.match(/^#([0-9a-f]{6})$/i);
      if (!hex) throw new Error(`Valor inesperado para --app-selected: ${value}`);
      const number = parseInt(hex[1], 16);
      return `rgb(${(number >> 16) & 255}, ${(number >> 8) & 255}, ${number & 255})`;
    });
    const readHover = () => page.evaluate(() => {
      const cell = document.querySelector('.gantt-table tbody td.gantt-col-day.gantt-cell-empty');
      if (!cell) throw new Error('No se encontró una celda vacía para validar el hover');
      const row = cell.closest('tr');
      return { cell: getComputedStyle(cell).backgroundColor, row: getComputedStyle(row).backgroundColor };
    });
    await page.mouse.move(0, 0);
    const before = await readHover();
    await page.locator('.gantt-table tbody td.gantt-col-day.gantt-cell-empty').first().hover();
    await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
    const after = await readHover();
    if (after.cell !== expectedSelected) {
      throw new Error(`El hover de la celda no usa el color de selección en tema ${themeName}: ${after.cell} (esperado ${expectedSelected})`);
    }
    if (after.row !== before.row) {
      throw new Error(`El hover de la celda cambió el fondo de la fila en tema ${themeName}: ${before.row} → ${after.row}`);
    }
  }

  // 5. Junta por campo: guardado individual, Undo solo revierte el campo y demo restaurada.
  const nameField = page.locator('.route-junta-block .junta-nombre').first();
  const originalName = (await nameField.inputValue()).trim();
  const newName = 'JUNTA TEST N1';
  const otherFieldsBefore = await page.evaluate(() => {
    const block = document.querySelector('.route-junta-block');
    return ['numero', 'consecutiva', 'fecha'].map(campo => block.querySelector('.junta-' + campo).value);
  });
  const updatePost = page.waitForResponse(response => response.url().includes('/api/ruta-procesos-junta-actualizar') && response.ok());
  await nameField.fill(newName);
  await nameField.blur();
  await updatePost;
  await waitForToast('REF guardado');
  const heading = (await page.locator('.route-junta-block .route-junta-name span').textContent()).trim();
  if (!heading.includes(newName)) throw new Error(`El encabezado de la junta no reflejó el nuevo nombre: "${heading}"`);
  // Sin reload, el botón Undo conserva su estado renderizado: recarga vía htmx para refrescar CanUndo.
  const hojaId = await page.locator('#gantt-hoja-select').inputValue();
  const forcedReload = page.waitForResponse(response => response.url().includes('/api/ruta-procesos?hoja=') && response.ok());
  await page.evaluate(hoja => window.htmx.ajax('GET', '/api/ruta-procesos?hoja=' + hoja, '#ruta-contenido'), hojaId);
  await forcedReload;
  await waitForHtmxReload();
  if (await page.locator('#btn-ruta-undo').isDisabled()) throw new Error('El botón Deshacer quedó deshabilitado tras guardar un campo de la junta');
  const undoPost2 = page.waitForResponse(response => response.url().includes('/api/ruta-procesos-undo') && response.ok());
  const undoReload2 = page.waitForResponse(response => response.url().includes('/api/ruta-procesos?hoja=') && response.ok());
  await page.locator('#btn-ruta-undo').click();
  await undoPost2;
  await undoReload2;
  await waitForHtmxReload();
  const nameAfterUndo = (await page.locator('.route-junta-block .junta-nombre').first().inputValue()).trim();
  if (nameAfterUndo !== originalName) throw new Error(`El Undo no restauró el nombre original de la junta: "${nameAfterUndo}"`);
  const otherFieldsAfter = await page.evaluate(() => {
    const block = document.querySelector('.route-junta-block');
    return ['numero', 'consecutiva', 'fecha'].map(campo => block.querySelector('.junta-' + campo).value);
  });
  if (JSON.stringify(otherFieldsAfter) !== JSON.stringify(otherFieldsBefore)) {
    throw new Error(`El Undo del nombre alteró otros campos de la junta: ${JSON.stringify(otherFieldsBefore)} → ${JSON.stringify(otherFieldsAfter)}`);
  }

  // Deja la interfaz como estaba: modo múltiple apagado.
  await page.locator(`.route-multi-toolbar[data-junta="${juntaId}"] .route-multi-toggle`).click();
  await page.evaluate(() => {
    window._modosMulti = {};
    window._seleccionMulti = {};
  });
}

async function validateRegresiones2026(page, setTheme) {
  const waitForHtmxReload = () => page.waitForFunction(() => document.querySelectorAll('.htmx-request').length === 0);
  const doubleRaf = () => page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
  const waitForValue = async (selector, expected, label) => {
    const deadline = Date.now() + 5_000;
    let actual = null;
    while (Date.now() < deadline) {
      actual = await page.locator(selector).inputValue().catch(() => null);
      if (actual === expected) return;
      await page.waitForTimeout(100);
    }
    throw new Error(`No se autocompletó ${label}: esperado ${expected}; actual ${JSON.stringify(actual)}`);
  };
  const descartarFormulario = async () => {
    await page.locator('button[aria-label="Cerrar formulario"]').click();
    await page.locator('#app-dialog').waitFor({ state: 'visible' });
    await page.locator('#app-dialog-confirm').click();
    await page.waitForFunction(() => (document.getElementById('app-dialog-title')?.textContent || '').trim() === 'Confirmar descarte');
    await page.locator('#app-dialog-confirm').click();
    await page.waitForFunction(() => !window.Alpine.store('modals').tiene('form-modal'));
  };

  if (await page.evaluate(() => window.Alpine?.store('modals')?.tiene('modal-ruta'))) {
    await page.locator('button[title="Cerrar Ruta de Procesos"]').click();
    await page.waitForFunction(() => !window.Alpine.store('modals').tiene('modal-ruta'));
  }

  // 1. Orden predeterminado de Pendientes: estatus preseleccionado y dirección ASC/DESC funcional.
  await page.evaluate(() => {
    const select = document.querySelector('#sort-order');
    if (!select) throw new Error('No se encontró el selector de orden #sort-order');
    const estatus = select.querySelector('option[value="estatus"]');
    if (!estatus) throw new Error('El selector de orden no ofrece la opción "estatus" (Pendientes)');
    if (!estatus.selected) throw new Error('El orden por estatus (Pendientes) no está preseleccionado al cargar la página');
    const dir = document.querySelector('#sort-dir');
    if (!dir) throw new Error('No se encontró el botón de dirección #sort-dir');
    const style = getComputedStyle(dir);
    if (style.display === 'none' || style.visibility === 'hidden' || dir.classList.contains('hidden')) {
      throw new Error('El botón de dirección está oculto con el orden por estatus (debe permitir ASC/DESC)');
    }
  });
  const dirVal = () => page.evaluate(() => document.getElementById('sort-dir-val')?.value || '');
  if ((await dirVal()) !== 'DESC') throw new Error(`La dirección inicial del orden Pendientes no es DESC: ${await dirVal()}`);
  const firstDirSwap = page.waitForResponse(r => r.url().includes('/api/filtrar-expedientes') && r.ok());
  await page.locator('#sort-dir').click();
  await firstDirSwap;
  await waitForHtmxReload();
  if ((await dirVal()) !== 'ASC') throw new Error(`Al alternar la dirección con orden Pendientes no cambió a ASC: ${await dirVal()}`);
  const secondDirSwap = page.waitForResponse(r => r.url().includes('/api/filtrar-expedientes') && r.ok());
  await page.locator('#sort-dir').click();
  await secondDirSwap;
  await waitForHtmxReload();
  if ((await dirVal()) !== 'DESC') throw new Error(`Al alternar la dirección con orden Pendientes no volvió a DESC: ${await dirVal()}`);
  const alternateSort = await page.evaluate(() => {
    const select = document.querySelector('#sort-order');
    const other = Array.from(select?.options || []).find(option => option.value && option.value !== 'estatus');
    return other ? other.value : '';
  });
  if (!alternateSort) throw new Error('No hay otro orden alternativo para validar el botón de dirección');
  const sortSwap = page.waitForResponse(r => r.url().includes('/api/filtrar-expedientes') && r.ok());
  await page.selectOption('#sort-order', alternateSort);
  await sortSwap;
  await waitForHtmxReload();
  await page.evaluate(alt => {
    const dir = document.querySelector('#sort-dir');
    if (!dir) throw new Error('No se encontró el botón de dirección #sort-dir');
    const style = getComputedStyle(dir);
    if (style.display === 'none' || style.visibility === 'hidden' || dir.classList.contains('hidden')) {
      throw new Error(`El botón de dirección permanece oculto con el orden "${alt}"`);
    }
  }, alternateSort);
  const sortBack = page.waitForResponse(r => r.url().includes('/api/filtrar-expedientes') && r.ok());
  await page.selectOption('#sort-order', 'estatus');
  await sortBack;
  await waitForHtmxReload();
  await page.evaluate(() => {
    const dir = document.querySelector('#sort-dir');
    if (!dir) throw new Error('No se encontró el botón de dirección #sort-dir');
    const style = getComputedStyle(dir);
    if (style.display === 'none' || style.visibility === 'hidden' || dir.classList.contains('hidden')) {
      throw new Error('El botón de dirección volvió a ocultarse con el orden por estatus');
    }
  });

  // 2. Modal de pendientes: columna Acción primera y scroll horizontal habilitado.
  const pendientesResponse = page.waitForResponse(r => r.url().includes('/api/pendientes') && r.ok());
  await page.locator('#app-sidebar .sidebar-nav-item').filter({ hasText: 'Pendientes' }).click();
  await pendientesResponse;
  await page.waitForFunction(() => window.Alpine.store('modals').tiene('modal-pendientes'));
  await page.waitForFunction(() => document.querySelector('#pendientes-contenido table'));
  await doubleRaf();
  const pendientesLayout = await page.evaluate(() => {
    const table = document.querySelector('#pendientes-contenido table');
    if (!table) throw new Error('El modal de pendientes no contiene una tabla');
    const rows = table.querySelectorAll('tbody tr');
    if (rows.length === 0) throw new Error('La BD demo no tiene documentos pendientes para validar el modal');
    const firstTh = table.querySelector('thead th');
    const firstTd = rows[0].querySelector('td');
    const scrollers = [document.querySelector('#pendientes-contenido'), ...table.querySelectorAll('.overflow-x-auto')]
      .filter(Boolean)
      .map(el => getComputedStyle(el).overflowX);
    return {
      actionHeader: /^ACCION/.test((firstTh?.textContent || '').trim().toUpperCase()),
      actionCell: Boolean(firstTd?.querySelector('button[title^="Editar"]')),
      scrollOk: scrollers.some(overflowX => overflowX === 'auto' || overflowX === 'scroll'),
      scrollers,
    };
  });
  if (!pendientesLayout.actionHeader && !pendientesLayout.actionCell) {
    throw new Error('La primera columna del modal de pendientes no es la acción (se espera "Acción" como primer encabezado)');
  }
  if (!pendientesLayout.scrollOk) {
    throw new Error(`El modal de pendientes no habilita el scroll horizontal: ${pendientesLayout.scrollers.join(', ')}`);
  }

  // 2b. Selector de módulo en Pendientes: filtra por módulo y vuelve a "Todos los módulos".
  const pendientesModulo = page.locator('#pendientes-modulo');
  await pendientesModulo.waitFor();
  const moduloAllText = (await pendientesModulo.locator('option[value=""]').textContent())?.trim() || '';
  if (!/todos los módulos/i.test(moduloAllText)) {
    throw new Error(`El selector de pendientes no ofrece "Todos los módulos": "${moduloAllText}"`);
  }
  const moduloValues = await pendientesModulo.locator('option:not([value=""])').evaluateAll(options => options.map(option => option.value));
  if (moduloValues.length === 0) throw new Error('El selector de pendientes no ofrece ninguna opción de módulo');
  let filteredModule = '';
  for (const value of moduloValues) {
    const filteredResponse = page.waitForResponse(r => r.url().includes('/api/pendientes') && r.url().includes('modulo=') && r.ok());
    await pendientesModulo.selectOption(value);
    await filteredResponse;
    await waitForHtmxReload();
    if ((await pendientesModulo.inputValue()) !== value) {
      throw new Error(`El selector de pendientes no conserva el módulo "${value}" tras filtrar`);
    }
    const hasTable = await page.evaluate(() => Boolean(document.querySelector('#pendientes-contenido table')));
    if (hasTable) { filteredModule = value; break; }
  }
  if (!filteredModule) throw new Error('Ningún módulo del selector de pendientes devolvió una tabla con registros');
  const allResponse = page.waitForResponse(r => r.url().includes('/api/pendientes') && r.ok());
  await pendientesModulo.selectOption('');
  await allResponse;
  await waitForHtmxReload();
  await page.waitForFunction(() => document.querySelector('#pendientes-contenido table'));
  if ((await pendientesModulo.inputValue()) !== '') {
    throw new Error('El selector de pendientes no volvió a "Todos los módulos"');
  }

  // 3. Apilamiento de modales: el formulario queda por encima de pendientes.
  const editResponse = page.waitForResponse(r => r.url().includes('/api/cargar-expediente') && r.ok());
  await page.locator('#pendientes-contenido tbody tr button[title^="Editar"]').first().click();
  await editResponse;
  await page.waitForFunction(() => window.Alpine.store('modals').tiene('form-modal'));
  await page.waitForFunction(() => document.querySelector('#form-expediente [x-data]'));
  await ensureNormalFormLayout(page);
  await page.waitForFunction(() => {
    const rect = document.getElementById('form-modal')?.getBoundingClientRect();
    return Boolean(rect && rect.width > 0 && rect.height > 0);
  });
  await doubleRaf();
  const stacking = await page.evaluate(() => {
    const pendientes = document.getElementById('modal-pendientes');
    const form = document.getElementById('form-modal');
    if (!pendientes || !form) throw new Error('No están abiertos pendientes y formulario para validar el apilamiento');
    const pRect = pendientes.getBoundingClientRect();
    const fRect = form.getBoundingClientRect();
    const left = Math.max(pRect.left, fRect.left);
    const top = Math.max(pRect.top, fRect.top);
    const right = Math.min(pRect.right, fRect.right);
    const bottom = Math.min(pRect.bottom, fRect.bottom);
    if (right - left < 100 || bottom - top < 100) {
      throw new Error('Los modales de pendientes y formulario no se solapan lo suficiente para validar el apilamiento');
    }
    const point = document.elementFromPoint((left + right) / 2, (top + bottom) / 2);
    return {
      topInForm: Boolean(point && form.contains(point)),
      formZ: Number.parseInt(getComputedStyle(form).zIndex, 10) || 0,
      pendientesZ: Number.parseInt(getComputedStyle(pendientes).zIndex, 10) || 0,
    };
  });
  if (!stacking.topInForm && !(stacking.formZ > stacking.pendientesZ)) {
    throw new Error(`El formulario no queda por encima del modal de pendientes: z-index ${stacking.formZ} / ${stacking.pendientesZ} y el centro del solape pertenece al modal inferior`);
  }

  // 4. Documentos libres: chip dentro de la caja y persistencia en documentos_texto.
  const docInput = page.locator('#form-expediente input[placeholder*="Escribir documento"]').first();
  await docInput.waitFor();
  await docInput.fill('DOC TEST REGRESION');
  await docInput.press('Enter');
  await doubleRaf();
  const docState = await page.evaluate(() => {
    const input = document.querySelector('#form-expediente input[placeholder*="Escribir documento"]');
    if (!input) throw new Error('No se encontró el campo de documento libre del formulario');
    const section = input.closest('[data-orden-excel]') || input.closest('.documents-box') || input.parentElement?.parentElement;
    const box = section?.querySelector('.documents-box');
    const chips = Array.from(section?.querySelectorAll('span') || [])
      .filter(el => el.textContent === 'DOC TEST REGRESION');
    const hidden = document.querySelector('#form-expediente input[type="hidden"][name="documentos_texto"]');
    return {
      chipCount: chips.length,
      chipInsideSection: chips.length > 0 && chips.every(chip => section.contains(chip)),
      chipInsideBox: box ? chips.length > 0 && chips.every(chip => box.contains(chip)) : null,
      hiddenValue: hidden?.value || null,
    };
  });
  if (docState.chipCount === 0) throw new Error('El documento libre no generó un chip en el formulario');
  if (!docState.chipInsideSection) throw new Error('El chip del documento libre quedó fuera de la caja de documentos del formulario');
  if (docState.chipInsideBox === false) throw new Error('El chip del documento libre quedó fuera de .documents-box');
  if (!docState.hiddenValue || !docState.hiddenValue.includes('DOC TEST REGRESION')) {
    throw new Error(`El formulario no persiste el documento libre en documentos_texto: ${JSON.stringify(docState.hiddenValue)}`);
  }
  const formTitle = (await page.locator('#form-titulo').textContent())?.trim() || '';
  if (!formTitle || /nuevo registro/i.test(formTitle)) {
    throw new Error(`El título del formulario no muestra el nombre del módulo: "${formTitle}"`);
  }

  await descartarFormulario();
  const pendientesClose = page.locator('#modal-pendientes .modal-panel-header .btn-icon');
  if (await pendientesClose.count()) await pendientesClose.click();
  else await page.evaluate(() => window.Alpine.store('modals').cerrar('modal-pendientes'));
  await page.waitForFunction(() => !window.Alpine.store('modals').tiene('modal-pendientes'));

  // 5. Vacaciones: autocompletado de fecha_hasta según modo calendario/hábiles.
  const vacacionesSwap = page.waitForResponse(r => r.url().includes('/api/cambiar-modulo?modulo=vacaciones') && r.ok());
  await page.locator('.btn-mod[data-module="vacaciones"]').click();
  await vacacionesSwap;
  await waitForHtmxReload();
  const nuevoResponse = page.waitForResponse(r => r.url().includes('/api/cargar-expediente') && r.ok());
  await page.locator('#btn-nuevo').click();
  await nuevoResponse;
  await page.waitForFunction(() => window.Alpine.store('modals').tiene('form-modal'));
  await ensureNormalFormLayout(page);
  await page.locator('#f-cantidad_dias').waitFor();
  const modoSelect = page.locator('#modo-dias');
  await modoSelect.waitFor();
  if ((await modoSelect.inputValue()) !== 'calendario') {
    throw new Error(`El modo de cálculo de días no inicia en calendario: ${await modoSelect.inputValue()}`);
  }
  await page.locator('#f-fecha_desde').fill('2026-02-02');
  await page.locator('#f-cantidad_dias').fill('5');
  await waitForValue('#f-fecha_hasta', '2026-02-06', 'fecha_hasta en modo calendario');
  if ((await page.locator('#f-cantidad_dias').inputValue()) !== '5') {
    throw new Error(`La cantidad de días muestra decimales: "${await page.locator('#f-cantidad_dias').inputValue()}" (esperado "5")`);
  }
  await modoSelect.selectOption('habiles');
  await page.locator('#f-fecha_desde').fill('2026-02-04');
  await waitForValue('#f-fecha_hasta', '2026-02-10', 'fecha_hasta en modo hábiles');
  if ((await page.locator('#f-cantidad_dias').inputValue()) !== '5') {
    throw new Error(`La cantidad de días cambió al pasar a hábiles: "${await page.locator('#f-cantidad_dias').inputValue()}" (esperado "5")`);
  }
  await descartarFormulario();
  const expedientesSwap = page.waitForResponse(r => r.url().includes('/api/cambiar-modulo?modulo=expedientes') && r.ok());
  await page.locator('.btn-mod[data-module="expedientes"]').click();
  await expedientesSwap;
  await waitForHtmxReload();

  // 6. Subfila: primer campo según OrdenExcel y sin fechas de creación/modificación.
  const expandButtonId = await page.evaluate(() => {
    const row = document.querySelector('#tabla-cuerpo tr:not([id^="subfila-"])');
    if (!row) throw new Error('No hay filas en la tabla para validar la subfila');
    const btn = row.querySelector('button[title="Ver detalle"]');
    if (!btn) throw new Error('No se encontró el botón de expansión de la subfila');
    btn.click();
    return btn.id;
  });
  const subfilaId = `subfila-${expandButtonId.replace(/^btn-/, '')}`;
  await page.waitForFunction(id => {
    const sub = document.getElementById(id);
    return sub && !sub.classList.contains('hidden');
  }, subfilaId);
  await doubleRaf();
  const subfilaLayout = await page.evaluate(id => {
    const card = document.querySelector(`#${id} .subrow-card`);
    if (!card) throw new Error('No se encontró .subrow-card en la subfila');
    const labels = Array.from(card.querySelectorAll('.text-gray-400'))
      .map(el => el.textContent.trim())
      .filter(text => text && text.endsWith(':'))
      .map(text => text.slice(0, -1).trim());
    if (labels.length === 0) throw new Error('La subfila no muestra campos con etiqueta');
    return {
      first: labels[0],
      labels,
      hasCreation: labels.includes('Fecha Creación'),
      hasModification: labels.includes('Última Modificación'),
    };
  }, subfilaId);
  if (subfilaLayout.first !== 'N° Correlativo') {
    throw new Error(`El primer campo de la subfila no sigue el OrdenExcel: "${subfilaLayout.first}" (esperado "N° Correlativo")`);
  }
  if (subfilaLayout.hasCreation || subfilaLayout.hasModification) {
    throw new Error('La subfila muestra "Fecha Creación" o "Última Modificación" pese a no estar en el OrdenExcel');
  }
  await page.evaluate(id => {
    const sub = document.getElementById(id);
    const btn = document.getElementById(id.replace(/^subfila-/, 'btn-'));
    if (sub && btn && !sub.classList.contains('hidden')) btn.click();
  }, subfilaId);

  // 7. Zoom de la tabla: contenido desbordado y scrollbar horizontal utilizable.
  await page.locator('#tabla-zoom-in').click();
  await page.locator('#tabla-zoom-in').click();
  await page.waitForFunction(() => document.getElementById('tabla-zoom-val')?.textContent === '120%');
  await doubleRaf();
  const zoomState = await page.evaluate(() => {
    const wrap = document.getElementById('tabla-zoom-wrap');
    if (!wrap) throw new Error('No se encontró el contenedor de zoom de la tabla');
    const scroller = wrap.parentElement;
    if (!scroller) throw new Error('No se encontró el contenedor con scroll de la tabla');
    const style = getComputedStyle(scroller);
    scroller.scrollLeft = 60;
    const applied = scroller.scrollLeft > 0;
    scroller.scrollLeft = 0;
    return {
      overflowX: style.overflowX,
      scrollbarWidth: style.scrollbarWidth,
      overflow: scroller.scrollWidth > scroller.clientWidth + 1,
      applied,
    };
  });
  if (!zoomState.overflow) {
    throw new Error('El zoom no genera contenido horizontal desbordado (scrollWidth <= clientWidth)');
  }
  const scrollable = zoomState.applied
    || zoomState.overflowX === 'auto'
    || zoomState.overflowX === 'scroll'
    || (zoomState.scrollbarWidth && zoomState.scrollbarWidth !== 'none');
  if (!scrollable) {
    throw new Error(`El contenedor de la tabla no permite desplazamiento horizontal con zoom: overflowX=${zoomState.overflowX}, scrollbarWidth=${zoomState.scrollbarWidth}`);
  }
  await page.locator('#tabla-zoom-val').click();
  await page.waitForFunction(() => document.getElementById('tabla-zoom-val')?.textContent === '100%');

  // 8. Hojas / Años: el modal lista hojas y marca la activa.
  const hojasButton = page.locator('#app-sidebar button').filter({ hasText: /Hojas|Años/ });
  if (await hojasButton.count() === 0) {
    const found = await page.evaluate(() => [...document.querySelectorAll('#app-sidebar button')]
      .some(b => /hojas|años/i.test(`${b.title || ''} ${b.textContent || ''}`)));
    if (!found) throw new Error('No se encontró el botón "Hojas / Años" en la barra lateral');
  }
  await hojasButton.click();
  await page.waitForFunction(() => {
    const modal = document.getElementById('modal-hojas');
    const rect = modal?.getBoundingClientRect();
    return Boolean(modal && rect.width > 0 && rect.height > 0);
  });
  const hojasState = await (async () => {
    const deadline = Date.now() + 8_000;
    let last = null;
    while (Date.now() < deadline) {
      last = await page.evaluate(() => {
        const modal = document.getElementById('modal-hojas');
        const body = modal?.querySelector('.modal-body');
        const years = Array.from(body?.querySelectorAll('div') || [])
          .filter(el => /\b\d{4}\b/.test(el.textContent || '') && !el.querySelector('input'))
          .length;
        const active = Array.from(body?.querySelectorAll('span') || [])
          .some(el => (el.textContent || '').trim() === 'ACTIVA');
        return { count: years, active };
      }).catch(() => ({ count: 0, active: false }));
      if (last.count > 0) return last;
      await page.waitForTimeout(150);
    }
    throw new Error(`El modal de hojas no listó ninguna hoja: ${JSON.stringify(last)}`);
  })();
  if (!hojasState.active) throw new Error('El modal de hojas no muestra ninguna hoja marcada como activa');
  await page.locator('#modal-hojas button[title="Cerrar"]').click();
  await page.waitForFunction(() => !window.Alpine.store('modals').tiene('modal-hojas'));

  // 9. Exportar PNG de Ruta no debe salir en blanco (html2canvas).
  const rutaButton = page.locator('button[title="Ruta de Procesos"]');
  if (await rutaButton.count()) {
    const routeOpen = page.waitForResponse(r => r.url().includes('/api/ruta-procesos') && r.ok());
    await rutaButton.click();
    await routeOpen;
    await page.waitForSelector('#gantt-chart-container .junta-block');
    const pngState = await page.evaluate(() => {
      const block = document.querySelector('.route-junta-block');
      if (!block) throw new Error('No hay bloques de junta para exportar el PNG de Ruta');
      const ancho = Math.max(1, block.offsetWidth);
      const alto = Math.max(1, block.offsetHeight);
      const scale = Math.min(1.5, 6000 / ancho, 6000 / alto);
      const windowWidth = Math.max(document.documentElement.scrollWidth, Math.ceil(block.offsetWidth) + 100);
      const windowHeight = Math.max(document.documentElement.scrollHeight, Math.ceil(block.offsetHeight) + 400);
      return html2canvas(block, {
        backgroundColor: '#ffffff',
        scale,
        windowWidth,
        windowHeight,
        onclone: function (doc) {
          const clon = doc.getElementById('gantt-chart-container');
          if (clon) {
            clon.style.overflow = 'visible';
            clon.style.maxHeight = 'none';
            clon.style.height = 'auto';
            clon.querySelectorAll('.route-gantt-scroll').forEach(function (s) {
              s.style.overflow = 'visible';
              s.style.maxHeight = 'none';
              s.style.height = 'auto';
            });
          }
          if (doc.body) { doc.body.style.height = 'auto'; doc.body.style.overflow = 'visible'; }
          if (doc.documentElement) { doc.documentElement.style.height = 'auto'; doc.documentElement.style.overflow = 'visible'; }
        },
      }).then(canvas => {
        const ctx = canvas.getContext('2d');
        const data = ctx.getImageData(0, 0, canvas.width, canvas.height).data;
        const colors = new Set();
        for (let i = 0; i < data.length && colors.size < 4; i += 64) {
          colors.add(data[i] + ',' + data[i + 1] + ',' + data[i + 2]);
        }
        return {
          width: canvas.width,
          height: canvas.height,
          colors: colors.size,
          scale,
          logicalWidth: canvas.width / scale,
          logicalHeight: canvas.height / scale,
          blockWidth: block.offsetWidth,
          blockHeight: block.offsetHeight,
        };
      }).catch(error => ({ error: String(error && error.message || error) }));
    });
    if (pngState.error) throw new Error(`html2canvas falló al renderizar la Ruta: ${pngState.error}`);
    if (!pngState.width || !pngState.height) throw new Error('html2canvas generó un lienzo vacío');
    if (pngState.colors < 2) throw new Error(`El PNG de Ruta salió en blanco (solo ${pngState.colors} color)`);
    if (Math.round(pngState.logicalHeight) < pngState.blockHeight - 2) {
      throw new Error(`El PNG de Ruta quedó recortado en vertical: lógico ${Math.round(pngState.logicalHeight)}px vs bloque ${pngState.blockHeight}px (escala ${pngState.scale})`);
    }
    if (Math.round(pngState.logicalWidth) < pngState.blockWidth - 2) {
      throw new Error(`El PNG de Ruta quedó recortado en horizontal: lógico ${Math.round(pngState.logicalWidth)}px vs bloque ${pngState.blockWidth}px (escala ${pngState.scale})`);
    }
    await page.evaluate(() => window.Alpine.store('modals').cerrar('modal-ruta'));
    await page.waitForFunction(() => !window.Alpine.store('modals').tiene('modal-ruta'));
  }

  // 10. Fijados / Acceso Rápido: abrir un registro fijado no debe fallar ni mostrar toast de error.
  await page.evaluate(() => {
    const store = window.Alpine?.store('toast');
    if (!store) throw new Error('No se encontró el store de toast para capturar notificaciones');
    if (!store.__smokePatched) {
      const original = store.mostrar.bind(store);
      store.mostrar = (msg, tipo) => {
        (window.__smokeToasts = window.__smokeToasts || []).push({ msg, tipo });
        return original(msg, tipo);
      };
      store.__smokePatched = true;
    }
    window.__smokeToasts = [];
  });
  const pinButton = page.locator('#tabla-cuerpo tr:not([id^="subfila-"]) button[title="Anclar"]').first();
  const fijadosBefore = await page.evaluate(() => {
    const store = window.Alpine?.store('fijados');
    if (!store) throw new Error('No se encontró el store de fijados para validar el Acceso Rápido');
    return [...store.lista];
  });
  const pinnedNow = fijadosBefore.length === 0;
  if (pinnedNow) {
    await pinButton.waitFor();
    await pinButton.click();
    await page.waitForFunction(() => window.Alpine.store('fijados').lista.length > 0);
  }
  const fijadosResponse = page.waitForResponse(r => r.url().includes('/api/cargar-expediente') && r.ok());
  await page.locator('#app-sidebar button[title="Fijados"]').click();
  await page.waitForFunction(() => {
    const modal = document.getElementById('modal-frecuentes');
    const rect = modal?.getBoundingClientRect();
    return Boolean(modal && rect.width > 0 && rect.height > 0);
  });
  const fijadosItems = page.locator('#modal-frecuentes .grid > div');
  await page.waitForFunction(() => document.querySelectorAll('#modal-frecuentes .grid > div').length > 0);
  await fijadosItems.first().click();
  await fijadosResponse;
  await page.waitForFunction(() => window.Alpine.store('modals').tiene('form-modal'));
  await ensureNormalFormLayout(page);
  const fijadosToast = await page.evaluate(() => {
    const captured = window.__smokeToasts || [];
    const error = captured.find(toast => toast.tipo === 'error' || /No se pudo cargar el registro/.test(toast.msg));
    return error ? error.msg : null;
  });
  if (fijadosToast) throw new Error(`Abrir un registro fijado mostró un toast de error: "${fijadosToast}"`);
  await page.locator('button[aria-label="Cerrar formulario"]').click();
  await page.waitForFunction(() => !window.Alpine.store('modals').tiene('form-modal'));
  if (pinnedNow) {
    await pinButton.click();
    await page.waitForFunction(() => window.Alpine.store('fijados').lista.length === 0);
  }

  // 11. REC-NEG: costo manual negativo que persiste tras blur, guardado y reapertura.
  await cambiarModulo(page, 'recobros');
  await abrirFormularioNuevo(page);
  await page.locator('#f-asunto').fill('REC-NEG SMOKE');
  await page.locator('#f-fech-per-ini-0').fill('2026-07-01');
  await page.locator('#f-fech-per-fin-0').fill('2026-07-15');
  await page.locator('#f-servicios').fill('1000,00');
  await page.locator('#f-beneficios').fill('500,00');
  await page.locator('#f-nota_debito_reverso').fill('200,00');
  const costoNegativo = page.locator('#f-costo_servicio_usd');
  await costoNegativo.fill('-1250,50');
  await costoNegativo.focus();
  await costoNegativo.blur();
  await waitForValue('#f-costo_servicio_usd', '-1250,50', 'costo manual negativo tras blur');
  await page.locator('#f-servicios').blur();
  await page.waitForTimeout(150);
  await doubleRaf();
  const estadoCostoNegativo = await page.evaluate(() => {
    const input = document.getElementById('f-costo_servicio_usd');
    const formElement = document.querySelector('#form-expediente [x-data]');
    const form = window.Alpine?.$data?.(formElement) || formElement?._x_dataStack?.[0];
    return {
      display: input?.value ?? null,
      registro: form?.registro?.costo_servicio_usd ?? null,
    };
  });
  if (estadoCostoNegativo.display !== '-1250,50' || String(estadoCostoNegativo.registro) !== '-1250.50') {
    throw new Error(`El costo manual negativo se convirtió o recalculó al salir del campo: display ${JSON.stringify(estadoCostoNegativo.display)}, registro ${JSON.stringify(estadoCostoNegativo.registro)}`);
  }
  const recobrosGuardado = page.waitForResponse(r => r.url().includes('/api/guardar-expediente') && r.ok());
  const recobrosRefresh = page.waitForResponse(r => r.url().includes('/api/filtrar-expedientes') && r.ok());
  await page.locator('button[aria-label="Guardar registro"]').click();
  await recobrosGuardado;
  await recobrosRefresh;
  await waitForHtmxReload();
  await page.waitForFunction(() => !window.Alpine.store('modals').tiene('form-modal'));
  const recobrosFila = page.locator('#tabla-cuerpo tr:not([id^="subfila-"])').filter({ hasText: 'REC-NEG SMOKE' }).first();
  await recobrosFila.waitFor({ state: 'visible' });
  const recobrosReapertura = page.waitForResponse(r => r.url().includes('/api/cargar-expediente') && r.ok());
  await recobrosFila.locator('button[title="Editar"]').click();
  await recobrosReapertura;
  await page.waitForFunction(() => window.Alpine.store('modals').tiene('form-modal'));
  await page.waitForFunction(() => {
    const formElement = document.querySelector('#form-expediente [x-data]');
    const form = window.Alpine?.$data?.(formElement) || formElement?._x_dataStack?.[0];
    return Number(form?.registro?.costo_servicio_usd) === -1250.5;
  });
  const costoReabierto = await page.evaluate(() => document.getElementById('f-costo_servicio_usd')?.value || '');
  if (!costoReabierto.includes('-1250')) {
    throw new Error(`El costo manual negativo no se conservó al reabrir el registro: ${JSON.stringify(costoReabierto)}`);
  }
  await cerrarFormularioFuerte(page);
  const recobrosVolver = page.waitForResponse(r => r.url().includes('/api/cambiar-modulo?modulo=expedientes') && r.ok());
  await page.locator('.btn-mod[data-module="expedientes"]').click();
  await recobrosVolver;
  await waitForHtmxReload();
}

const CAPTURE_DETAIL_MARGIN = 12;

async function waitForHtmxSettled(page) {
  await page.waitForFunction(() => document.querySelectorAll('.htmx-request').length === 0);
  await page.waitForTimeout(120);
}

async function prepareCaptureState(page) {
  await page.evaluate(theme => {
    localStorage.setItem('baseaccess_theme', theme);
    const shell = document.body?._x_dataStack?.find(component => typeof component.setTheme === 'function');
    if (shell?.setTheme) shell.setTheme(theme);
  }, tema);
  await page.waitForFunction(expected => document.body.dataset.theme === expected, tema);
  await page.evaluate(async () => {
    const appDialog = document.getElementById('app-dialog');
    if (appDialog && !appDialog.classList.contains('hidden')) {
      const cancel = document.getElementById('app-dialog-cancel');
      if (cancel && !cancel.classList.contains('hidden')) cancel.click();
      else document.getElementById('app-dialog-confirm')?.click();
    }
    const catalogos = document.getElementById('catalogos-modal');
    if (catalogos && !catalogos.classList.contains('hidden')) window.cerrarGestionCatalogos?.();
    const modals = window.Alpine?.store('modals');
    if (modals) [...modals.stack].forEach(id => modals.cerrar(id));
  });
  await page.waitForFunction(() => {
    const modals = window.Alpine?.store('modals');
    const appDialog = document.getElementById('app-dialog');
    const catalogos = document.getElementById('catalogos-modal');
    return Boolean(modals && modals.stack.length === 0
      && appDialog?.classList.contains('hidden')
      && catalogos?.classList.contains('hidden'));
  });
  await page.waitForFunction(() => document.querySelectorAll('.htmx-request').length === 0);
  await page.evaluate(() => {
    window.scrollTo(0, 0);
    ['#form-modal', '#modal-ruta', '#ruta-contenido', '#modal-pendientes'].forEach(selector => {
      const element = document.querySelector(selector);
      if (element) { element.scrollTop = 0; element.scrollLeft = 0; }
    });
    const formBody = document.querySelector('#form-expediente > .modal-body');
    if (formBody) { formBody.scrollTop = 0; formBody.scrollLeft = 0; }
    document.querySelectorAll('.route-gantt-scroll').forEach(scroll => { scroll.scrollLeft = 0; scroll.scrollTop = 0; });
  });
  await page.evaluate(() => document.fonts?.ready);
  await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
  await page.mouse.move(0, 0);
}

async function ensureSidebarExpanded(page) {
  await page.evaluate(() => {
    const shell = document.body?._x_dataStack?.find(component => typeof component.setTheme === 'function');
    if (shell) {
      shell.sidebarCollapsed = false;
      localStorage.setItem('baseaccess_sidebar_collapsed', 'false');
    }
  });
  await page.waitForFunction(() => {
    const sidebar = document.getElementById('app-sidebar');
    if (!sidebar) return false;
    const style = getComputedStyle(sidebar);
    const rect = sidebar.getBoundingClientRect();
    const label = sidebar.querySelector('.sidebar-label');
    const labelRect = label?.getBoundingClientRect();
    return !sidebar.classList.contains('is-collapsed')
      && style.display !== 'none' && style.visibility !== 'hidden'
      && rect.width > 0 && rect.height > 0
      && Boolean(labelRect && labelRect.width > 0 && labelRect.height > 0);
  });
  await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
}

async function captureContext(page, name) {
  const original = page.viewportSize();
  try {
    await page.setViewportSize({ width: 1280, height: 800 });
    await ensureSidebarExpanded(page);
    await page.screenshot({ path: path.join(outputDir, name), animations: 'disabled' });
  } finally {
    if (original) await page.setViewportSize(original);
  }
}

async function captureDetail(page, name, selector) {
  const original = page.viewportSize();
  try {
    await page.setViewportSize({ width: 1440, height: 900 });
    const selectors = Array.isArray(selector) ? selector : [selector];
    await page.evaluate(({ list, name }) => {
      for (const current of list) {
        const element = document.querySelector(current);
        if (!element) throw new Error(`No se encontró "${current}" para la captura ${name}`);
        element.scrollIntoView({ block: 'nearest', inline: 'nearest' });
      }
    }, { list: selectors, name });
    await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
    const box = await page.evaluate(({ list, name }) => {
      let left = Infinity;
      let top = Infinity;
      let right = -Infinity;
      let bottom = -Infinity;
      for (const current of list) {
        const element = document.querySelector(current);
        if (!element) throw new Error(`No se encontró "${current}" para la captura ${name}`);
        const style = getComputedStyle(element);
        const rect = element.getBoundingClientRect();
        if (style.display === 'none' || style.visibility === 'hidden' || rect.width <= 0 || rect.height <= 0) {
          throw new Error(`El elemento "${current}" no es visible para la captura ${name}`);
        }
        left = Math.min(left, rect.left);
        top = Math.min(top, rect.top);
        right = Math.max(right, rect.right);
        bottom = Math.max(bottom, rect.bottom);
      }
      return { left, top, right, bottom };
    }, { list: selectors, name });
    const pad = CAPTURE_DETAIL_MARGIN;
    const clip = {
      x: Math.max(0, box.left - pad),
      y: Math.max(0, box.top - pad),
      width: box.right - box.left + pad * 2,
      height: box.bottom - box.top + pad * 2,
    };
    clip.width = Math.min(clip.width, 1440 - clip.x);
    clip.height = Math.min(clip.height, 900 - clip.y);
    if (clip.width <= 0 || clip.height <= 0) {
      throw new Error(`La captura de detalle ${name} quedó fuera del viewport`);
    }
    await page.screenshot({ path: path.join(outputDir, name), animations: 'disabled', clip });
  } finally {
    if (original) await page.setViewportSize(original);
  }
}

async function captureMobile(page, name, prepare) {
  const original = page.viewportSize();
  try {
    await page.setViewportSize({ width: 390, height: 844 });
    if (prepare) await prepare(page);
    await page.screenshot({ path: path.join(outputDir, name), animations: 'disabled' });
  } finally {
    if (original) await page.setViewportSize(original);
    await page.evaluate(() => {
      const shell = document.body?._x_dataStack?.find(component => typeof component.setTheme === 'function');
      if (shell) shell.sidebarOpen = false;
    });
  }
}

async function cambiarModulo(page, moduleKey) {
  const swap = page.waitForResponse(r => r.url().includes(`/api/cambiar-modulo?modulo=${moduleKey}`) && r.ok());
  await page.locator(`.btn-mod[data-module="${moduleKey}"]`).click();
  await swap;
  await waitForHtmxSettled(page);
  await page.waitForFunction(moduleKey => document.getElementById('active-module-val')?.value === moduleKey, moduleKey);
}

async function abrirFormularioNuevo(page) {
  const response = page.waitForResponse(r => r.url().includes('/api/cargar-expediente') && r.ok());
  await page.locator('#btn-nuevo').click();
  await response;
  await page.waitForFunction(() => window.Alpine.store('modals').tiene('form-modal'));
  await ensureNormalFormLayout(page);
  await page.waitForSelector('#form-expediente [x-data]');
}

async function abrirFormularioEdicion(page, index = 0) {
  const response = page.waitForResponse(r => r.url().includes('/api/cargar-expediente') && r.ok());
  await page.locator('button[title="Editar"]').nth(index).click();
  await response;
  await page.waitForFunction(() => window.Alpine.store('modals').tiene('form-modal'));
  await ensureNormalFormLayout(page);
  await page.waitForSelector('#form-expediente [x-data]');
}

async function cerrarFormularioFuerte(page) {
  await page.evaluate(() => window.Alpine.store('modals').cerrar('form-modal'));
  await page.waitForFunction(() => !window.Alpine.store('modals').tiene('form-modal'));
}

async function capturasManual(page) {
  // ── 1. Orientación e Inicio ─────────────────────────────────────────────
  await prepareCaptureState(page);
  await captureContext(page, 'inicio-aplicacion-completa.png');

  await prepareCaptureState(page);
  await ensureSidebarExpanded(page);
  await captureDetail(page, 'inicio-menu-lateral.png', '#app-sidebar');

  await prepareCaptureState(page);
  await captureMobile(page, 'inicio-menu-movil.png', async () => {
    const toggle = page.locator('.mobile-menu-toggle');
    await toggle.waitFor({ state: 'visible' });
    await toggle.click();
    await page.waitForFunction(() => document.getElementById('app-sidebar')?.classList.contains('is-open'));
  });

  await prepareCaptureState(page);
  const expandButton = page.locator('#tabla-cuerpo tr:not([id^="subfila-"]) button[title="Ver detalle"]').first();
  await expandButton.click();
  await page.locator('#tabla-cuerpo tr[id^="subfila-"]').first().waitFor({ state: 'visible' });
  await waitForHtmxSettled(page);
  await captureContext(page, 'inicio-detalle-registro.png');
  await expandButton.click();
  await page.waitForFunction(() => {
    const sub = document.querySelector('#tabla-cuerpo tr[id^="subfila-"]');
    return !sub || sub.classList.contains('hidden');
  });

  await prepareCaptureState(page);
  const pendientesResponse = page.waitForResponse(r => r.url().includes('/api/pendientes') && r.ok());
  await page.locator('#app-sidebar button[title="Pendientes"]').click();
  await pendientesResponse;
  await page.waitForFunction(() => window.Alpine.store('modals').tiene('modal-pendientes'));
  await page.waitForFunction(() => {
    const contenido = document.querySelector('#pendientes-contenido');
    if (!contenido?.querySelector('table')) return false;
    const style = getComputedStyle(contenido);
    const rect = contenido.getBoundingClientRect();
    return style.display !== 'none' && style.visibility !== 'hidden' && rect.width > 0 && rect.height > 0;
  });
  await captureDetail(page, 'inicio-pendientes.png', '#modal-pendientes .modal-content');
  await page.evaluate(() => window.Alpine.store('modals').cerrar('modal-pendientes'));
  await page.waitForFunction(() => !window.Alpine.store('modals').tiene('modal-pendientes'));

  await prepareCaptureState(page);
  const pinButton = page.locator('#tabla-cuerpo tr:not([id^="subfila-"]) button[title="Anclar"]').first();
  const fijadosBefore = await page.evaluate(() => window.Alpine.store('fijados').lista.length);
  const pinnedNow = fijadosBefore === 0;
  try {
    if (pinnedNow) {
      await pinButton.waitFor();
      await pinButton.click();
      await page.waitForFunction(() => window.Alpine.store('fijados').lista.length > 0);
    }
    await page.locator('#app-sidebar button[title="Fijados"]').click();
    await page.waitForFunction(() => {
      const modal = document.getElementById('modal-frecuentes');
      const rect = modal?.getBoundingClientRect();
      return Boolean(modal && rect.width > 0 && rect.height > 0);
    });
    await page.waitForFunction(() => document.querySelectorAll('#modal-frecuentes .grid > div').length > 0);
    await captureDetail(page, 'inicio-fijados.png', '#modal-frecuentes .modal-content');
  } finally {
    await page.evaluate(() => window.Alpine.store('modals').cerrar('modal-frecuentes'));
    await page.waitForFunction(() => !window.Alpine.store('modals').tiene('modal-frecuentes'));
    if (pinnedNow) {
      await pinButton.click();
      await page.waitForFunction(() => window.Alpine.store('fijados').lista.length === 0);
    }
  }

  await prepareCaptureState(page);
  await page.locator('#app-sidebar button[title="Gestionar hojas/años"]').click();
  await page.waitForFunction(() => {
    const modal = document.getElementById('modal-hojas');
    const rect = modal?.getBoundingClientRect();
    return Boolean(modal && rect.width > 0 && rect.height > 0);
  });
  await page.waitForFunction(() => {
    const modal = document.getElementById('modal-hojas');
    const body = modal?.querySelector('.modal-body');
    const years = Array.from(body?.querySelectorAll('div') || [])
      .filter(el => /\b\d{4}\b/.test(el.textContent || '') && !el.querySelector('input'));
    const active = Array.from(body?.querySelectorAll('span') || [])
      .some(el => (el.textContent || '').trim() === 'ACTIVA');
    return years.length > 0 && active;
  });
  await captureDetail(page, 'inicio-hojas-anios.png', '#modal-hojas .modal-content');
  await page.locator('#modal-hojas button[title="Cerrar"]').click();
  await page.waitForFunction(() => !window.Alpine.store('modals').tiene('modal-hojas'));

  await prepareCaptureState(page);
  await cambiarModulo(page, 'requisiciones');
  await captureContext(page, 'inicio-modulo-activo.png');
  await cambiarModulo(page, 'expedientes');

  // ── 2. Operaciones comunes ──────────────────────────────────────────────
  await prepareCaptureState(page);
  await page.evaluate(() => {
    const pageSize = document.getElementById('page-size-val');
    if (pageSize) pageSize.value = '10';
  });
  const searchResponse = page.waitForResponse(r => r.url().includes('/api/filtrar-expedientes') && r.url().includes('q=DEMO-100') && r.ok());
  await page.locator('#search').fill('DEMO-100');
  await searchResponse;
  await waitForHtmxSettled(page);
  await page.waitForFunction(() => document.querySelectorAll('#tabla-cuerpo tr:not([id^="subfila-"])').length > 0);
  await captureContext(page, 'buscar-resultados.png');

  const emptyResponse = page.waitForResponse(r => r.url().includes('/api/filtrar-expedientes') && r.url().includes('q=ZZZ') && r.ok());
  await page.locator('#search').fill('ZZZ-INEXISTENTE');
  await emptyResponse;
  await waitForHtmxSettled(page);
  await page.waitForFunction(() => /No hay registros en la base de datos/.test(document.querySelector('#vista-tabla')?.textContent || ''));
  await captureContext(page, 'buscar-sin-resultados.png');
  const clearSearchResponse = page.waitForResponse(r => r.url().includes('/api/filtrar-expedientes') && r.ok() && new URL(r.url()).searchParams.get('q') === '');
  await page.locator('#search').fill('');
  await clearSearchResponse;
  await waitForHtmxSettled(page);

  await prepareCaptureState(page);
  await page.evaluate(() => {
    const pageSize = document.getElementById('page-size-val');
    if (pageSize) pageSize.value = '2';
  });
  const zoomResponse = page.waitForResponse(r => r.url().includes('/api/filtrar-expedientes') && r.url().includes('page_size=2') && r.ok());
  await page.evaluate(() => window.refrescarTabla());
  await zoomResponse;
  await waitForHtmxSettled(page);
  await page.waitForFunction(() => document.querySelectorAll('#paginacion-controles button[title="Primera página"]').length > 0);
  await captureContext(page, 'tabla-orden-paginacion-zoom.png');
  await page.evaluate(() => {
    const pageSize = document.getElementById('page-size-val');
    if (pageSize) pageSize.value = '10';
  });
  const restoreResponse = page.waitForResponse(r => r.url().includes('/api/filtrar-expedientes') && r.url().includes('page_size=10') && r.ok());
  await page.evaluate(() => window.refrescarTabla());
  await restoreResponse;
  await waitForHtmxSettled(page);

  await prepareCaptureState(page);
  await captureContext(page, 'registro-nuevo-contexto.png');

  // Formulario general con datos representativos.
  await prepareCaptureState(page);
  await abrirFormularioNuevo(page);
  await page.locator('#f-solped').fill('DEMO-CAPTURA-01');
  const gerenciaSelect = page.locator('#f-id_gerencia');
  const gerenciaValue = await gerenciaSelect.locator('option:not([value=""])').first().getAttribute('value');
  await gerenciaSelect.selectOption(gerenciaValue);
  await page.evaluate(() => window.Alpine.nextTick());
  await captureDetail(page, 'registro-formulario-general.png', '#form-expediente [data-fieldset="general"]');

  const docSelect = page.locator('#form-expediente [data-catalog-name="documento"]');
  const docOptions = await docSelect.locator('option:not([value=""])').evaluateAll(options => options.slice(0, 2).map(option => option.value));
  if (docOptions.length < 2) throw new Error('No hay suficientes documentos de catálogo para registro-documentos-catalogo');
  await docSelect.selectOption(docOptions[0]);
  await page.evaluate(() => window.Alpine.nextTick());
  await docSelect.selectOption(docOptions[1]);
  await page.evaluate(() => window.Alpine.nextTick());
  await page.waitForFunction(() => document.querySelectorAll('#form-expediente .documents-box .doc-chip').length >= 2);
  await captureDetail(page, 'registro-documentos-catalogo.png', [
    '#form-expediente .documents-box',
    '#form-expediente select[data-catalog-name="documento"]',
  ]);

  const chipCount = await page.locator('#form-expediente .documents-box .doc-chip-remove').count();
  for (let index = chipCount - 1; index >= 0; index -= 1) {
    await page.locator('#form-expediente .documents-box .doc-chip-remove').nth(index).click();
  }
  await page.evaluate(() => window.Alpine.nextTick());
  await page.waitForFunction(() => document.querySelectorAll('#form-expediente .documents-box .doc-chip').length === 0);
  const libreInput = page.locator('#form-expediente input[placeholder*="Escribir documento"]');
  await libreInput.fill('DOCUMENTO LIBRE DEMO MANUAL');
  await libreInput.press('Enter');
  await page.evaluate(() => window.Alpine.nextTick());
  await page.waitForFunction(() => Array.from(document.querySelectorAll('#form-expediente .documents-box .doc-chip-text'))
    .some(el => el.textContent.trim() === 'DOCUMENTO LIBRE DEMO MANUAL'));
  await captureDetail(page, 'registro-documento-libre.png', [
    '#form-expediente .documents-box',
    '#form-expediente input[placeholder*="Escribir documento"]',
  ]);

  await page.getByRole('button', { name: 'Cerrar formulario' }).click();
  await page.locator('#app-dialog').waitFor({ state: 'visible' });
  if ((await page.locator('#app-dialog-title').textContent())?.trim() !== 'Cambios sin guardar') {
    throw new Error('La confirmación de descarte no muestra el título "Cambios sin guardar"');
  }
  if ((await page.locator('#app-dialog-confirm').textContent())?.trim() !== 'Descartar') {
    throw new Error('La confirmación de descarte no ofrece el botón "Descartar"');
  }
  await captureDetail(page, 'registro-descartar-confirmacion.png', '#app-dialog .app-dialog-panel');
  await page.keyboard.press('Escape');
  await page.locator('#app-dialog').waitFor({ state: 'hidden' });
  await cerrarFormularioFuerte(page);

  // Papelera con un registro eliminado y recuperable.
  await prepareCaptureState(page);
  const filaDemo1006 = page.locator('#tabla-cuerpo tr:not([id^="subfila-"])').filter({ hasText: 'DEMO-1006' }).first();
  await filaDemo1006.locator('.fila-check').check();
  await page.locator('#seleccion-bar').waitFor({ state: 'visible' });
  const deleteResponse = page.waitForResponse(r => r.url().includes('/api/eliminar-seleccion') && r.ok());
  await page.locator('button[title="Mover a la papelera los registros seleccionados"]').click();
  await page.locator('#app-dialog').waitFor({ state: 'visible' });
  await page.locator('#app-dialog-confirm').click();
  await deleteResponse;
  await waitForHtmxSettled(page);
  await page.waitForFunction(() => document.querySelectorAll('#tabla-cuerpo tr:not([id^="subfila-"])').length === 6);
  await page.locator('#app-sidebar button[title="Ver y recuperar registros eliminados"]').click();
  await page.waitForFunction(() => {
    const modal = document.getElementById('modal-papelera');
    const rect = modal?.getBoundingClientRect();
    return Boolean(modal && rect.width > 0 && rect.height > 0);
  });
  await page.waitForFunction(() => {
    const modal = document.getElementById('modal-papelera');
    const rows = modal?.querySelectorAll('tbody tr') || [];
    return rows.length >= 1 && /DEMO-1006/.test(modal.textContent || '');
  });
  await captureDetail(page, 'registro-papelera-restaurar.png', '#modal-papelera .modal-content');
  await page.locator('#modal-papelera button[title="Cerrar"]').click();
  await page.waitForFunction(() => !window.Alpine.store('modals').tiene('modal-papelera'));

  // ── 3. Guías de módulos ─────────────────────────────────────────────────
  await prepareCaptureState(page);
  await abrirFormularioEdicion(page, 0);
  const frentesInput = page.locator('#f-cantidad_frentes');
  await frentesInput.fill('3');
  await frentesInput.dispatchEvent('input');
  await frentesInput.dispatchEvent('change');
  await page.locator('#frentes-adicionales-section').waitFor({ state: 'visible' });
  await page.waitForFunction(() => Array.from(document.querySelectorAll('#frentes-adicionales-section article'))
    .filter(article => {
      const style = getComputedStyle(article);
      const rect = article.getBoundingClientRect();
      return style.display !== 'none' && style.visibility !== 'hidden' && rect.width > 0 && rect.height > 0;
    }).length >= 2);
  await captureDetail(page, 'modulo-expedientes-frentes.png', '#frentes-adicionales-section');
  await cerrarFormularioFuerte(page);

  const moduleCaptures = [
    { module: 'requisiciones', name: 'modulo-requisiciones-formulario.png', selector: '#form-expediente [data-fieldset="general"]',
      fields: [['#f-descripcion_materiales', 'Materiales ficticios de demostración para el manual'], ['#f-serial_equipo', 'SERIAL-DEMO-2026'], ['#f-pase_sicesma', 'SICESMA-2026-0001']] },
    { module: 'memorandums', name: 'modulo-memorandums-formulario.png', selector: '#form-expediente [data-fieldset="general"]',
      fields: [['#f-asunto', 'Memorándum ficticio sobre suministros de demostración']] },
    { module: 'recobros', name: 'modulo-recobros-costo-manual.png', selector: '#form-expediente [data-fieldset="costos"]',
      fields: [['#f-asunto', 'Recobro ficticio de servicios de demostración'], ['#f-fech-per-ini-0', '2026-06-01'], ['#f-fech-per-fin-0', '2026-06-15'], ['#f-servicios', '1000,00'], ['#f-beneficios', '500,00'], ['#f-nota_debito_reverso', '200,00'], ['#f-costo_servicio_usd', '1250,00']] },
    { module: 'valuaciones', name: 'modulo-valuaciones-formulario.png', selector: '#form-expediente [data-fieldset="costos"]',
      fields: [['#f-solped', 'DEMO-2001'], ['#f-nro_proforma', 'PROFORMA-DEMO-001'], ['#f-monto_valuacion', '250000']] },
    { module: 'aprobacion_jd', name: 'modulo-aprobacion-jd-formulario.png', selector: '#form-expediente [data-fieldset="general"]',
      fields: [['#f-solped', 'DEMO-3001'], ['#f-cantidad_frentes', '2'], ['#f-presupuesto_base_bs', '5000000,00']] },
    { module: 'certificacion_bdu', name: 'modulo-certificacion-bdu-formulario.png', selector: '#form-expediente [data-fieldset="costos"]',
      fields: [['#f-presupuesto_base_total_usd', '120000,00'], ['#f-monto_contrato', '115000,00'], ['#f-monto_ejecutado', '45000,00']] },
    { module: 'vacaciones', name: 'modulo-vacaciones-formulario.png', selector: '#form-expediente [data-fieldset="general"]',
      fields: [['#f-anio', '2026'], ['#f-cantidad_dias', '5'], ['#f-fecha_desde', '2026-02-02']] },
    { module: 'reposos_medicos', name: 'modulo-reposos-formulario.png', selector: '#form-expediente [data-fieldset="general"]',
      fields: [['#f-dias_periodo', '7'], ['#f-fecha_desde', '2026-03-02'], ['#f-fecha_hasta', '2026-03-08']] },
  ];
  for (const capture of moduleCaptures) {
    await prepareCaptureState(page);
    await cambiarModulo(page, capture.module);
    await abrirFormularioNuevo(page);
    for (const [selector, value] of capture.fields) {
      const field = page.locator(selector);
      await field.waitFor({ state: 'visible' });
      await field.fill(value);
    }
    if (capture.module === 'recobros') {
      // El costo es el último campo: sin blur no dispara el formateo onBlur.
      await page.locator('#f-costo_servicio_usd').blur();
      await page.waitForFunction(() => document.getElementById('f-costo_servicio_usd')?.value === '1250,00');
    }
    if (capture.module === 'vacaciones') {
      await page.waitForFunction(() => document.getElementById('f-fecha_hasta')?.value === '2026-02-06');
    }
    await page.evaluate(() => window.Alpine.nextTick());
    await captureDetail(page, capture.name, capture.selector);
    await cerrarFormularioFuerte(page);
  }
  await prepareCaptureState(page);
  await cambiarModulo(page, 'expedientes');

  // ── 4. Deshacer y rehacer ───────────────────────────────────────────────
  await prepareCaptureState(page);
  await abrirFormularioEdicion(page, 0);
  await page.locator('#f-solped').fill('DEMO-HISTORIAL-01');
  await page.waitForTimeout(450);
  await page.locator('#btn-form-undo').click();
  await page.waitForTimeout(350);
  await captureDetail(page, 'historial-formulario.png', '#form-modal .modal-panel-header');
  await cerrarFormularioFuerte(page);

  await prepareCaptureState(page);
  await cambiarModulo(page, 'requisiciones');
  await abrirFormularioNuevo(page);
  await page.locator('#f-descripcion_materiales').fill('Materiales ficticios de demostración para el manual');
  const saveResponse = page.waitForResponse(r => r.url().includes('/api/guardar-expediente') && r.ok());
  const refreshResponse = page.waitForResponse(r => r.url().includes('/api/filtrar-expedientes') && r.ok());
  await page.locator('button[aria-label="Guardar registro"]').click();
  await saveResponse;
  await refreshResponse;
  await waitForHtmxSettled(page);
  await page.waitForFunction(() => !document.getElementById('btn-module-undo')?.disabled);
  await captureContext(page, 'historial-modulo.png');
  await prepareCaptureState(page);
  await cambiarModulo(page, 'expedientes');

  // ── 5. Ruta de Procesos ─────────────────────────────────────────────────
  await prepareCaptureState(page);
  await captureContext(page, 'ruta-contexto.png');

  await prepareCaptureState(page);
  const routeResponse = page.waitForResponse(r => r.url().includes('/api/ruta-procesos') && r.ok());
  await page.locator('button[title="Ruta de Procesos"]').click();
  await routeResponse;
  await page.waitForSelector('#gantt-chart-container .junta-block');
  await page.waitForSelector('.gantt-cell-active');
  await page.waitForFunction(() => window.Alpine.store('modals').tiene('modal-ruta'));
  await captureDetail(page, 'ruta-hoja-junta.png', ['.route-sheet-selector', '.route-junta-fields']);
  await captureDetail(page, 'ruta-semanas-procesos.png', '.route-gantt-layout');
  await captureDetail(page, 'ruta-leyendas-celdas.png', ['.route-gantt-layout', '.route-legends-panel']);

  const juntaId = await page.evaluate(() => document.querySelector('#modal-ruta .gantt-table[data-junta]')?.dataset.junta || '');
  if (!juntaId) throw new Error('No se encontró la junta de Ruta para la selección múltiple');
  await page.locator(`.route-multi-toolbar[data-junta="${juntaId}"] .route-multi-toggle`).click();
  await page.waitForFunction(juntaId => (
    !document.querySelector(`.route-multi-extras[data-junta="${juntaId}"]`)?.classList.contains('hidden')
  ), juntaId);
  const legendValues = await page.locator(`#route-multi-leyenda-${juntaId} option`).evaluateAll(options => options.map(option => option.value));
  if (legendValues.length < 1) throw new Error('No hay leyendas disponibles para la selección múltiple de Ruta');
  await page.selectOption(`#route-multi-leyenda-${juntaId}`, legendValues[legendValues.length - 1]);
  const selectedCells = await page.evaluate(juntaId => {
    const table = document.querySelector(`.gantt-table[data-junta="${juntaId}"]`);
    const triggers = [...table.querySelectorAll('td.gantt-col-day:not(.gantt-cell-active) .gantt-cell-trigger')];
    const picked = triggers.slice(0, 3);
    picked.forEach(trigger => trigger.click());
    return picked.length;
  }, juntaId);
  if (selectedCells !== 3) throw new Error('No hay celdas vacías suficientes para la selección múltiple de Ruta');
  await page.waitForFunction(({ juntaId }) => (
    (document.getElementById(`route-multi-info-${juntaId}`)?.textContent || '').trim() === '3 días'
  ), { juntaId });
  if (await page.locator(`#route-multi-aplicar-${juntaId}`).isDisabled()) {
    throw new Error('El botón Aplicar quedó deshabilitado con 3 días seleccionados');
  }
  await captureDetail(page, 'ruta-seleccion-multiple.png', [`.route-multi-toolbar[data-junta="${juntaId}"]`, '.route-gantt-scroll']);
  await page.locator(`.route-multi-toolbar[data-junta="${juntaId}"] .route-multi-toggle`).click();
  await page.evaluate(() => {
    window._modosMulti = {};
    window._seleccionMulti = {};
  });
  await page.locator('button[title="Cerrar Ruta de Procesos"]').click();
  await page.waitForFunction(() => !window.Alpine.store('modals').tiene('modal-ruta'));

  // ── 6. Catálogos y exportación ──────────────────────────────────────────
  await prepareCaptureState(page);
  await abrirFormularioNuevo(page);
  await page.getByRole('button', { name: 'Gestionar validaciones' }).click();
  await page.waitForFunction(() => !document.getElementById('catalogos-modal')?.classList.contains('hidden'));
  await page.waitForFunction(() => document.querySelectorAll('#catalogo-tabla option').length > 0);
  await page.selectOption('#catalogo-tabla', 'gerencia');
  await page.waitForFunction(() => document.querySelectorAll('#catalogo-valores > div').length > 0);
  await page.waitForFunction(() => /valores disponibles/.test(document.getElementById('catalogos-status')?.textContent || ''));
  await captureDetail(page, 'catalogos-gestion-validaciones.png', '#catalogos-modal .modal-content');
  await page.getByRole('button', { name: 'Cerrar gestión de catálogos' }).click();
  await page.waitForFunction(() => document.getElementById('catalogos-modal')?.classList.contains('hidden'));
  await cerrarFormularioFuerte(page);

  await prepareCaptureState(page);
  await page.locator('#app-sidebar button[title="Exportar Excel"]').click();
  await page.waitForFunction(() => window.Alpine.store('modals').tiene('export-modal'));
  await page.waitForFunction(() => document.querySelectorAll('#exp-columnas .exp-checkbox-label').length > 0);
  await page.waitForFunction(() => document.querySelectorAll('#exp-filtros-dinamicos .exp-filter-input').length >= 2);
  await captureDetail(page, 'exportacion-filtros-columnas.png', '#export-modal .modal-content');
  await page.evaluate(() => window.Alpine.store('modals').cerrar('export-modal'));
  await page.waitForFunction(() => !window.Alpine.store('modals').tiene('export-modal'));

  // ── 7. Problemas frecuentes ─────────────────────────────────────────────
  await prepareCaptureState(page);
  await abrirFormularioNuevo(page);
  await page.locator('#f-fecha_recibido').fill('2026-06-20');
  await page.locator('#f-fecha_devuelto').fill('2026-06-10');
  await page.locator('button[aria-label="Guardar registro"]').click();
  await page.waitForSelector('#toast-container .toast.error');
  await captureDetail(page, 'problema-validacion-guardar.png', '#toast-container .toast:last-child');
  await cerrarFormularioFuerte(page);

  await prepareCaptureState(page);
  await page.locator('#app-sidebar button[title="Exportar Excel"]').click();
  await page.waitForFunction(() => window.Alpine.store('modals').tiene('export-modal'));
  await page.waitForFunction(() => document.querySelectorAll('#exp-columnas .exp-checkbox-label').length > 0);
  await page.locator('#export-modal input[type="date"]').first().fill('2030-01-01');
  await page.locator('#export-modal .modal-panel-footer .btn-primary').click();
  await page.waitForSelector('#toast-container .toast.error');
  await captureDetail(page, 'problema-exportacion-sin-datos.png', '#toast-container .toast:last-child');
  await page.evaluate(() => window.Alpine.store('modals').cerrar('export-modal'));
  await page.waitForFunction(() => !window.Alpine.store('modals').tiene('export-modal'));

  await prepareCaptureState(page);
  await cambiarModulo(page, 'reposos_medicos');
  await abrirFormularioNuevo(page);
  await page.getByRole('button', { name: 'Gestionar validaciones' }).click();
  await page.waitForFunction(() => !document.getElementById('catalogos-modal')?.classList.contains('hidden'));
  await page.waitForFunction(() => document.querySelectorAll('#catalogo-tabla option').length > 0);
  await page.selectOption('#catalogo-tabla', 'documento');
  await page.waitForFunction(() => /0 valores disponibles/.test(document.getElementById('catalogos-status')?.textContent || ''));
  await captureDetail(page, 'problema-catalogo-sin-opciones.png', '#catalogos-modal .modal-content');
  await page.getByRole('button', { name: 'Cerrar gestión de catálogos' }).click();
  await page.waitForFunction(() => document.getElementById('catalogos-modal')?.classList.contains('hidden'));
  await cerrarFormularioFuerte(page);
  await prepareCaptureState(page);
  await cambiarModulo(page, 'expedientes');
}

async function validateExportSinNavegacion(page) {
  const urlAntes = page.url();
  await page.evaluate(() => {
    const store = window.Alpine?.store('toast');
    if (!store) throw new Error('No se encontró el store de toast para validar la exportación sin navegación');
    if (!store.__smokePatched) {
      const original = store.mostrar.bind(store);
      store.mostrar = (msg, tipo) => {
        (window.__smokeToasts = window.__smokeToasts || []).push({ msg, tipo });
        return original(msg, tipo);
      };
      store.__smokePatched = true;
    }
    window.__smokeToasts = [];
  });
  try {
    await page.locator('button[title="Exportar Excel"]').click();
    await page.waitForFunction(() => window.Alpine.store('modals').tiene('export-modal'));
    await page.waitForFunction(() => document.querySelectorAll('#exp-columnas .exp-checkbox-label').length > 0);
    await page.waitForFunction(() => document.querySelectorAll('.htmx-request').length === 0);

    const downloadPromise = page.waitForEvent('download', { timeout: 20_000 }).then(download => download, () => null);
    await page.locator('#export-modal .modal-panel-footer .btn-primary').click();
    const download = await downloadPromise;
    await page.waitForFunction(() => (window.__smokeToasts || []).some(toast => toast.tipo === 'success' || toast.tipo === 'error'));

    const exportState = await page.evaluate(() => {
      const toasts = window.__smokeToasts || [];
      const success = toasts.find(toast => toast.tipo === 'success');
      const error = toasts.find(toast => toast.tipo === 'error');
      const sidebar = document.getElementById('app-sidebar');
      const sidebarRect = sidebar?.getBoundingClientRect();
      const modal = document.getElementById('export-modal');
      const modalRect = modal?.getBoundingClientRect();
      return {
        successMsg: success?.msg || null,
        errorMsg: error?.msg || null,
        sidebarVisible: Boolean(sidebar && sidebarRect.width > 0 && sidebarRect.height > 0),
        modalVisible: Boolean(modal && modalRect.width > 0 && modalRect.height > 0),
        badRequestText: /Bad Request|400 Bad Request/.test(document.body.textContent || ''),
      };
    });
    if (page.url() !== urlAntes) {
      throw new Error(`Exportar Excel navegó fuera de la aplicación: ${urlAntes} → ${page.url()}`);
    }
    if (exportState.badRequestText) throw new Error('El DOM muestra un error HTTP 400 tras exportar (navegación previa)');
    if (!exportState.modalVisible) throw new Error('El modal de exportación se cerró tras exportar (navegación previa)');
    if (!exportState.sidebarVisible) throw new Error('La aplicación dejó de ser visible tras exportar (navegación previa)');
    if (exportState.successMsg === 'Exportación completada.') {
      if (download) {
        const nombre = download.suggestedFilename() || '';
        if (!/\.xlsx$/i.test(nombre)) {
          throw new Error(`El archivo exportado no tiene extensión .xlsx: "${nombre}"`);
        }
      }
    } else if (exportState.errorMsg) {
      // El backend devolvió error: la app debe seguir viva sin navegación.
    } else {
      throw new Error('No apareció toast de éxito ni de error tras exportar');
    }
  } finally {
    await page.evaluate(() => window.Alpine?.store('modals')?.cerrar('export-modal')).catch(() => {});
    await page.waitForFunction(() => !window.Alpine.store('modals').tiene('export-modal')).catch(() => {});
  }
}

async function validateManual(page) {
  const globalManual = page.locator('button[title="Abrir manual de usuario"]');
  await globalManual.click();
  await page.locator('#manual-modal[role="dialog"][aria-modal="true"][aria-labelledby="manual-modal-title"]').waitFor();
  await page.waitForFunction(() => document.activeElement?.hasAttribute('data-manual-close'));
  await page.waitForFunction(() => document.querySelector('.manual-frame')?.contentWindow?.location.pathname === '/manual/');
  const frame = page.frameLocator('.manual-frame');
  const parseColor = value => {
    const channels = value.match(/[\d.]+/g)?.slice(0, 3).map(Number);
    if (channels?.length !== 3 || channels.some(channel => !Number.isFinite(channel))) {
      throw new Error(`Color calculado inesperado en el manual: ${value}`);
    }
    return channels;
  };
  const luminance = value => {
    const [red, green, blue] = parseColor(value).map(channel => {
      const normalized = channel / 255;
      return normalized <= 0.04045 ? normalized / 12.92 : ((normalized + 0.055) / 1.055) ** 2.4;
    });
    return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
  };
  const colorDistance = (left, right) => {
    const a = parseColor(left);
    const b = parseColor(right);
    return Math.hypot(a[0] - b[0], a[1] - b[1], a[2] - b[2]);
  };
  const contrastRatio = (foreground, background) => {
    const lighter = Math.max(luminance(foreground), luminance(background));
    const darker = Math.min(luminance(foreground), luminance(background));
    return (lighter + 0.05) / (darker + 0.05);
  };
  const assertContrast = (theme, layers) => {
    for (const [layer, colors, minimum = 4.5] of layers) {
      const ratio = contrastRatio(colors.text, colors.background);
      if (ratio < minimum) {
        throw new Error(`Contraste insuficiente en ${layer} para ${theme}: ${ratio.toFixed(2)} (mínimo ${minimum.toFixed(1)}; texto ${colors.text}; fondo ${colors.background})`);
      }
    }
  };
  const setManualTheme = async theme => {
    const changed = await page.evaluate(nextTheme => {
      const shell = document.body?._x_dataStack?.find(component => typeof component.setTheme === 'function');
      if (!shell) return false;
      shell.setTheme(nextTheme);
      return true;
    }, theme);
    if (!changed) throw new Error('No se encontró el mecanismo setTheme de la aplicación para validar el manual');
    await page.waitForFunction(expected => {
      const manualRoot = document.querySelector('.manual-frame')?.contentDocument?.documentElement;
      return document.body.dataset.theme === expected && manualRoot?.dataset.theme === expected;
    }, theme);
    await page.evaluate(() => new Promise(resolve => {
      const manualWindow = document.querySelector('.manual-frame')?.contentWindow;
      if (!manualWindow) { resolve(); return; }
      manualWindow.requestAnimationFrame(() => manualWindow.requestAnimationFrame(resolve));
    }));
    await page.waitForTimeout(250);
  };
  const readManualTheme = () => page.evaluate(() => {
    const manualFrame = document.querySelector('.manual-frame');
    const doc = manualFrame?.contentDocument;
    const view = manualFrame?.contentWindow;
    if (!doc || !view) throw new Error('No se pudo inspeccionar el documento del manual');
    const required = (element, name) => {
      if (!element) throw new Error(`No se encontró ${name} para validar el tema del manual`);
      return element;
    };
    const effectiveBackground = (element, name) => {
      let current = required(element, name);
      while (current) {
        const color = view.getComputedStyle(current).backgroundColor;
        const channels = color.match(/[\d.]+/g)?.map(Number) || [];
        if (channels.length < 4 || channels[3] > 0.01) return color;
        current = current.parentElement;
      }
      throw new Error(`No se encontró un fondo visible para ${name} del manual`);
    };
    const inspect = (element, name) => {
      const target = required(element, name);
      return {
        background: effectiveBackground(target, name),
        text: view.getComputedStyle(target).color,
      };
    };
    const optionalInspect = (element, name) => element ? inspect(element, name) : null;
    const contentSurface = required(doc.querySelector('.manual-content'), 'el contenido del manual');
    const navigationControl = required(doc.querySelector('.manual-navigation a'), 'un control de navegación');
    return {
      parentTheme: document.body.dataset.theme,
      rootTheme: doc.documentElement.dataset.theme,
      canvas: effectiveBackground(doc.body, 'el lienzo'),
      page: effectiveBackground(doc.querySelector('.manual-page'), 'la página'),
      content: effectiveBackground(contentSurface, `el elemento ${contentSurface.tagName.toLowerCase()}`),
      contrast: {
        body: inspect(doc.body, 'el cuerpo'),
        page: inspect(doc.querySelector('.manual-page'), 'la página'),
        normalText: inspect(doc.querySelector('.manual-content p'), 'el texto normal'),
        link: inspect(doc.querySelector('.manual-content a'), 'un enlace'),
        blockquote: optionalInspect(doc.querySelector('.manual-content blockquote'), 'una cita'),
        code: optionalInspect(doc.querySelector('.manual-content code'), 'el código'),
        toolbarText: inspect(doc.querySelector('.manual-home'), 'el texto de la barra de herramientas'),
        navigationText: inspect(navigationControl, 'el texto de navegación'),
        navigationBorder: {
          background: effectiveBackground(navigationControl, 'el control de navegación'),
          text: view.getComputedStyle(navigationControl).borderTopColor,
        },
      },
    };
  });
  try {
    await setManualTheme('light');
    const light = await readManualTheme();
    await setManualTheme('dark');
    const dark = await readManualTheme();

    for (const [theme, values] of [['claro', light], ['oscuro', dark]]) {
      if (values.rootTheme !== values.parentTheme) {
        throw new Error(`El tema ${theme} del manual no coincide con la aplicación: ${values.rootTheme} / ${values.parentTheme}`);
      }
    }
    for (const layer of ['canvas', 'page', 'content']) {
      if (colorDistance(light[layer], dark[layer]) < 6) {
        throw new Error(`El fondo ${layer} del manual no cambia entre temas: ${light[layer]} / ${dark[layer]}`);
      }
    }
    for (const [layer, color] of [['lienzo', dark.canvas], ['página', dark.page]]) {
      if (luminance(color) > 0.85) throw new Error(`El fondo de ${layer} del manual permanece blanco en tema oscuro: ${color}`);
    }
    for (const [layer, color] of [['lienzo', light.canvas], ['página', light.page]]) {
      if (luminance(color) < 0.55) throw new Error(`El fondo de ${layer} del manual no permanece claro en tema claro: ${color}`);
    }
    assertContrast('el tema oscuro del manual', [
      ['texto del cuerpo', dark.contrast.body],
      ['texto de la página', dark.contrast.page],
      ['texto normal', dark.contrast.normalText],
      ['enlaces', dark.contrast.link],
      ...(dark.contrast.blockquote ? [['texto atenuado de cita', dark.contrast.blockquote]] : []),
      ...(dark.contrast.code ? [['texto de código', dark.contrast.code]] : []),
      ['texto de la barra de herramientas', dark.contrast.toolbarText],
      ['texto de los controles de navegación', dark.contrast.navigationText],
      ['borde de los controles de navegación', dark.contrast.navigationBorder, 3.0],
    ]);
  } finally {
    await setManualTheme('dark');
  }

  const browserInstance = page.context().browser();
  if (!browserInstance) throw new Error('No se pudo crear una página independiente para validar el manual');
  const standaloneContext = await browserInstance.newContext({
    viewport: { width: 1280, height: 800 },
    colorScheme: 'dark',
    locale: 'es-VE',
    timezoneId: 'UTC',
    reducedMotion: 'reduce',
  });
  const standalonePage = await standaloneContext.newPage();
  let printMediaActive = false;
  const readStandaloneManual = () => standalonePage.evaluate(() => {
    const required = (element, name) => {
      if (!element) throw new Error(`No se encontró ${name} para validar el manual independiente`);
      return element;
    };
    const effectiveBackground = (element, name) => {
      let current = required(element, name);
      while (current) {
        const color = getComputedStyle(current).backgroundColor;
        const channels = color.match(/[\d.]+/g)?.map(Number) || [];
        if (channels.length < 4 || channels[3] > 0.01) return color;
        current = current.parentElement;
      }
      throw new Error(`No se encontró un fondo visible para ${name} del manual independiente`);
    };
    const inspect = (element, name) => {
      const target = required(element, name);
      return {
        background: effectiveBackground(target, name),
        text: getComputedStyle(target).color,
      };
    };
    const optionalInspect = (element, name) => element ? inspect(element, name) : null;
    const navigationControl = required(document.querySelector('.manual-navigation a'), 'un control de navegación');
    return {
      standalone: window.parent === window,
      rootTheme: document.documentElement.dataset.theme,
      storedTheme: localStorage.getItem('baseaccess_theme'),
      surfaces: {
        canvas: effectiveBackground(document.body, 'el lienzo'),
        page: effectiveBackground(document.querySelector('.manual-page'), 'la página'),
        code: optionalInspect(document.querySelector('.manual-content code'), 'el código')?.background,
        toolbar: effectiveBackground(document.querySelector('.manual-toolbar'), 'la barra de herramientas'),
      },
      contrast: {
        body: inspect(document.body, 'el cuerpo'),
        page: inspect(document.querySelector('.manual-page'), 'la página'),
        normalText: inspect(document.querySelector('.manual-content p'), 'el texto normal'),
        link: optionalInspect(document.querySelector('.manual-content a'), 'un enlace'),
        blockquote: optionalInspect(document.querySelector('.manual-content blockquote'), 'una cita'),
        code: optionalInspect(document.querySelector('.manual-content code'), 'el código'),
        tableHeader: optionalInspect(document.querySelector('.manual-content th'), 'el encabezado de tabla'),
        tableCell: optionalInspect(document.querySelector('.manual-content td'), 'una celda de tabla'),
        toolbarText: inspect(document.querySelector('.manual-home'), 'el texto de la barra de herramientas'),
        navigationText: inspect(navigationControl, 'el texto de navegación'),
        navigationBorder: {
          background: effectiveBackground(navigationControl, 'el control de navegación'),
          text: getComputedStyle(navigationControl).borderTopColor,
        },
      },
    };
  });
  const setStoredStandaloneTheme = async theme => {
    await standalonePage.evaluate(nextTheme => localStorage.setItem('baseaccess_theme', nextTheme), theme);
    await standalonePage.reload({ waitUntil: 'domcontentloaded' });
    await standalonePage.waitForFunction(expected => (
      window.parent === window
      && document.documentElement.dataset.theme === expected
      && localStorage.getItem('baseaccess_theme') === expected
    ), theme);
    await standalonePage.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
  };

  try {
    await standalonePage.goto(`${baseURL}/manual/`, { waitUntil: 'domcontentloaded' });
    await setStoredStandaloneTheme('light');
    const standaloneLight = await readStandaloneManual();
    await setStoredStandaloneTheme('dark');
    const standaloneDark = await readStandaloneManual();

    for (const [theme, values] of [['claro', standaloneLight], ['oscuro', standaloneDark]]) {
      if (!values.standalone) throw new Error(`El manual ${theme} no se abrió como página independiente`);
      if (values.rootTheme !== values.storedTheme) {
        throw new Error(`El manual independiente no aplicó el tema ${theme} almacenado: ${values.rootTheme} / ${values.storedTheme}`);
      }
    }
    const surfaceLayers = ['canvas', 'page', 'toolbar'];
    if (standaloneLight.surfaces.code && standaloneDark.surfaces.code) surfaceLayers.push('code');
    for (const layer of surfaceLayers) {
      if (colorDistance(standaloneLight.surfaces[layer], standaloneDark.surfaces[layer]) < 6) {
        throw new Error(`La superficie ${layer} del manual independiente no sigue el tema almacenado: ${standaloneLight.surfaces[layer]} / ${standaloneDark.surfaces[layer]}`);
      }
    }
    const luminanceLayers = ['canvas', 'page'];
    if (standaloneLight.surfaces.code && standaloneDark.surfaces.code) luminanceLayers.push('code');
    for (const layer of luminanceLayers) {
      if (luminance(standaloneLight.surfaces[layer]) <= luminance(standaloneDark.surfaces[layer]) + 0.08) {
        throw new Error(`La superficie ${layer} del manual independiente no pasa de clara a oscura con el tema almacenado`);
      }
    }

    await standalonePage.goto(`${baseURL}/manual/reposos-medicos.md`, { waitUntil: 'domcontentloaded' });
    await standalonePage.waitForFunction(() => (
      window.parent === window
      && document.documentElement.dataset.theme === 'dark'
      && localStorage.getItem('baseaccess_theme') === 'dark'
    ));
    const standaloneTableDark = await readStandaloneManual();
    assertContrast('el tema oscuro del manual', [
      ['texto del cuerpo', standaloneTableDark.contrast.body],
      ['texto de la página', standaloneTableDark.contrast.page],
      ['texto normal', standaloneTableDark.contrast.normalText],
      ['texto de la barra de herramientas', standaloneTableDark.contrast.toolbarText],
      ['texto de los controles de navegación', standaloneTableDark.contrast.navigationText],
      ['borde de los controles de navegación', standaloneTableDark.contrast.navigationBorder, 3.0],
      ...(standaloneTableDark.contrast.link ? [['enlaces', standaloneTableDark.contrast.link]] : []),
      ...(standaloneTableDark.contrast.blockquote ? [['texto atenuado de cita', standaloneTableDark.contrast.blockquote]] : []),
      ...(standaloneTableDark.contrast.code ? [['texto de código', standaloneTableDark.contrast.code]] : []),
    ]);

    await standalonePage.emulateMedia({ media: 'print' });
    printMediaActive = true;
    await standalonePage.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
    const printed = await readStandaloneManual();
    for (const [layer, colors] of [
      ['cuerpo', printed.contrast.body],
      ['página', printed.contrast.page],
      ...(printed.contrast.code ? [['código', printed.contrast.code]] : []),
      ...(printed.contrast.tableHeader ? [['encabezado de tabla', printed.contrast.tableHeader]] : []),
      ...(printed.contrast.tableCell ? [['celdas de tabla', printed.contrast.tableCell]] : []),
    ]) {
      if (luminance(colors.background) < 0.9 || luminance(colors.text) > 0.15) {
        throw new Error(`El estilo de impresión de ${layer} no usa una superficie clara con texto oscuro: ${colors.background} / ${colors.text}`);
      }
    }
    await standalonePage.emulateMedia({ media: 'screen' });
    printMediaActive = false;
  } finally {
    if (printMediaActive && !standalonePage.isClosed()) await standalonePage.emulateMedia({ media: 'screen' });
    if (!standalonePage.isClosed()) await standalonePage.close();
    await standaloneContext.close();
  }
  if (await frame.locator('button[onclick="window.print()"]').isVisible()) throw new Error('El manual no debe mostrar un botón de impresión');
  await frame.getByRole('link', { name: /^Siguiente:/ }).click();
  await page.waitForFunction(() => document.querySelector('.manual-frame')?.contentWindow?.location.pathname === '/manual/conceptos-basicos.md');
  await frame.getByRole('link', { name: /^Anterior:/ }).click();
  await page.waitForFunction(() => document.querySelector('.manual-frame')?.contentWindow?.location.pathname === '/manual/');
  if (await frame.getByRole('link', { name: 'Anterior' }).getAttribute('aria-disabled') !== 'true') throw new Error('La navegación anterior debe estar deshabilitada en la portada');
  await page.locator('#search').focus();
  await page.waitForFunction(() => document.activeElement?.hasAttribute('data-manual-close'));
  const lastFocusable = frame.locator('a[href], button, input, select, textarea, [tabindex]:not([tabindex="-1"])').last();
  await lastFocusable.focus();
  await page.keyboard.press('Tab');
  await page.waitForFunction(() => document.activeElement?.hasAttribute('data-manual-close'));
  await page.keyboard.press('Escape');
  await page.waitForFunction(() => !window.Alpine.store('modals').tiene('manual-modal'));
  await page.waitForFunction(() => document.activeElement?.getAttribute('title') === 'Abrir manual de usuario');
  await globalManual.click();
  await page.locator('[data-manual-close]').click();
  await page.waitForFunction(() => document.activeElement?.getAttribute('title') === 'Abrir manual de usuario');
  if (await page.evaluate(() => document.activeElement?.getAttribute('title') !== 'Abrir manual de usuario')) throw new Error('Cierre no restaura el foco contextual');
  await globalManual.click();
  await page.locator('#manual-modal').click({ position: { x: 2, y: 2 } });
  await page.waitForFunction(() => document.activeElement?.getAttribute('title') === 'Abrir manual de usuario');
  if (await page.evaluate(() => document.activeElement?.getAttribute('title') !== 'Abrir manual de usuario')) throw new Error('Backdrop no restaura el foco');
  for (const [module, chapter, heading] of moduleChapters) {
    const swap = page.waitForResponse(r => r.url().includes(`/api/cambiar-modulo?modulo=${module}`) && r.ok());
    await page.locator(`.btn-mod[data-module="${module}"]`).click();
    await swap;
    await page.waitForFunction(() => document.querySelectorAll('.htmx-request').length === 0);
    await page.evaluate(mod => window.abrirAyudaModulo(mod), module);
    await page.waitForFunction(expected => document.querySelector('.manual-frame')?.contentWindow?.location.pathname === expected, `/manual/${chapter}.md`);
    const frame = page.frameLocator('.manual-frame');
    await frame.locator('h1').waitFor();
    if ((await frame.locator('h1').textContent())?.trim() !== heading) throw new Error(`Capítulo inesperado para ${module}`);
    await page.evaluate(() => window.Alpine.store('modals').cerrarManual());
  }
  await page.locator('button[title="Abrir manual de usuario"]').click();
  await page.waitForFunction(() => document.querySelector('.manual-frame')?.contentWindow?.location.pathname === '/manual/');
  await page.evaluate(() => window.Alpine.store('modals').cerrarManual());
  await page.setViewportSize({ width: 390, height: 844 });
  await page.evaluate(() => window.abrirManual());
  await page.waitForFunction(() => document.querySelector('.manual-frame')?.contentWindow?.location.pathname === '/manual/');
  await page.frameLocator('.manual-frame').locator('.manual-navigation').waitFor({ state: 'visible' });
  const mobileManualLayout = await page.evaluate(() => {
    const iframe = document.querySelector('.manual-frame');
    const documentBody = iframe?.contentDocument?.body;
    const navigation = iframe?.contentDocument?.querySelector('.manual-navigation');
    if (!iframe || !documentBody || !navigation) return null;
    const navigationRect = navigation.getBoundingClientRect();
    const styles = iframe.contentWindow.getComputedStyle(navigation);
    const viewportWidth = iframe.contentDocument.documentElement.clientWidth;
    const viewportHeight = iframe.contentDocument.documentElement.clientHeight;
    const withinViewport = navigationRect.left >= 0 && navigationRect.top >= 0
      && navigationRect.right <= viewportWidth && navigationRect.bottom <= viewportHeight;
    return {
      hasNoHorizontalOverflow: documentBody.scrollWidth <= documentBody.clientWidth + 1,
      visible: styles.visibility !== 'hidden' && styles.display !== 'none' && navigationRect.width > 0 && navigationRect.height > 0,
      withinViewport,
      nonzeroDimensions: navigationRect.width > 0 && navigationRect.height > 0,
    };
  });
  if (!mobileManualLayout?.hasNoHorizontalOverflow) throw new Error('El manual tiene desbordamiento horizontal en el viewport móvil');
  if (!mobileManualLayout.visible || !mobileManualLayout.withinViewport) {
    throw new Error('La navegación del manual no es visible en el viewport móvil');
  }
  await page.evaluate(() => window.Alpine.store('modals').cerrarManual());
  await page.evaluate(() => window.abrirAyudaModulo('reposos_medicos'));
  await page.waitForFunction(() => document.querySelector('.manual-frame')?.contentWindow?.location.pathname === '/manual/reposos-medicos.md');
  const manualModalVisible = await page.evaluate(() => {
    const modal = document.querySelector('#manual-modal');
    return modal ? modal.getBoundingClientRect().width > 0 && modal.getBoundingClientRect().height > 0 : false;
  });
  if (!manualModalVisible) throw new Error('El manual contextual no es visible en el viewport móvil');
  await page.evaluate(() => window.Alpine.store('modals').cerrarManual());
}

async function main() {
  if (!validateOnly) await mkdir(outputDir, { recursive: true });
  await reservePort();
  baseURL = `http://${host}:${port}`;
  await buildServer();
  await releasePort();
  server = spawn(serverExecutable, ['-addr', `${host}:${port}`], {
    cwd: root,
    detached: process.platform !== 'win32',
    env: { ...process.env, TZ: 'UTC', MANUAL_SMOKE_TOKEN: smokeToken },
    stdio: ['ignore', 'pipe', 'pipe'],
  });
  server.once('error', error => { serverError = error; });
  for (const stream of [server.stdout, server.stderr]) {
    stream.setEncoding('utf8');
    stream.on('data', chunk => { serverOutput = (serverOutput + chunk).slice(-16_384); });
  }

  await waitForServer();
  const openResponse = await fetch(`${baseURL}/api/abrir-bd`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
    body: new URLSearchParams({ path: database }),
  });
  if (!openResponse.ok) throw new Error(`No se pudo abrir la BD demo: ${await openResponse.text()}`);

  browser = await launchChromium();
  try {
    const context = await browser.newContext({
      viewport: { width: 1440, height: 900 },
      deviceScaleFactor: 1,
      colorScheme: tema,
      locale: 'es-VE',
      timezoneId: 'UTC',
      reducedMotion: 'reduce',
    });
    await context.addInitScript(theme => {
      localStorage.setItem('baseaccess_theme', theme);
      localStorage.setItem('baseaccess_sidebar_collapsed', 'false');
    }, tema);
    await context.route(/^https:\/\/(fonts\.googleapis\.com|fonts\.gstatic\.com)\//, route => route.abort());
    const page = await context.newPage();
    await page.goto(`${baseURL}/?modulo=expedientes`, { waitUntil: 'domcontentloaded' });
    await waitForUI(page);
    await page.waitForSelector('#tabla-cuerpo tr:not([id^="subfila-"])');
    await validateTableThemes(page);
    await validateExportSinNavegacion(page);
    if (validateOnly) {
      await validateManual(page);
      return;
    }
    await capturasManual(page);
    await context.close();
  } finally {
    await browser.close();
  }
}

async function handleSignal(signal) {
  if (shuttingDown) return;
  shuttingDown = true;
  stopServer(signal);
  await browser?.close();
  exitCode = signal === 'SIGINT' ? 130 : 143;
}

process.once('SIGINT', () => { void handleSignal('SIGINT'); });
process.once('SIGTERM', () => { void handleSignal('SIGTERM'); });

let exitCode = 0;
try {
  await main();
} catch (error) {
  if (!shuttingDown) exitCode = 1;
  console.error(error.stack || error);
} finally {
  await releasePort();
  stopServer();
  if (server && server.exitCode === null) {
    await Promise.race([new Promise(resolve => server.once('exit', resolve)), new Promise(resolve => setTimeout(resolve, 3_000))]);
    if (server.exitCode === null) {
      stopServer('SIGKILL');
      await new Promise(resolve => server.once('exit', resolve));
    }
  }
  if (!server || server.exitCode !== null) await rm(serverExecutable, { force: true });
}
process.exitCode = exitCode;
