/*
 * Calculadora BaseAccess — componente Alpine autocontenido del modal 'sumas-modal'.
 * Nombre del data: 'calculadora' (el antiguo 'calculadoraSumas' de alpine-app.js
 * queda inerte). Cargado entre alpine-directives.js y alpine.min.js.
 *
 * Comportamiento:
 *  - Cada fila es una operacion con modo (+ , − , × , ÷), valor y % opcional.
 *  - El % solo aplica en filas de suma/resta y se calcula sobre el total
 *    acumulado hasta esa fila. Ej.: "+100" y luego "− 20%" da 80.
 *  - En filas ×/÷ el campo % se deshabilita y se ignora.
 *  - Los fijados se guardan con signo propio (+/−) y el total es su suma
 *    algebraica.
 */
(function () {
  'use strict';

  function parsearValor(str) {
    var clean = String(str || '').replace(/\./g, '').replace(',', '.');
    var num = parseFloat(clean);
    return isNaN(num) || !isFinite(num) ? 0 : num;
  }

  function parsearPct(str) {
    var num = parseFloat(String(str || '').replace(',', '.'));
    return isNaN(num) || !isFinite(num) ? 0 : num;
  }

  function formatearES(num) {
    if (typeof num !== 'number' || !isFinite(num)) num = 0;
    // Intenta el locale nativo: si el motor lo soporta aplica el separador
    // de miles y el punto decimal; en algunos motores (WebView2) cae al
    // locale del sistema y 1000 sale "1000", así que se verifica el
    // resultado con un valor de prueba antes de usarlo.
    try {
      var prueba = (1000).toLocaleString('es-ES', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
      var esEstilo = prueba.indexOf('.') !== -1 && (prueba.indexOf(',') === -1 || prueba.indexOf('.') < prueba.indexOf(','));
      if (esEstilo) {
        return num.toLocaleString('es-ES', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
      }
    } catch (e) {}
    // Respaldo manual: separador de miles con punto y coma decimal.
    var neg = num < 0;
    var valor = Math.abs(num);
    var conDecimales = valor.toFixed(2);
    var partes = conDecimales.split('.');
    var entero = partes[0].replace(/\B(?=(\d{3})+(?!\d))/g, '.');
    return (neg ? '-' : '') + entero + ',' + (partes[1] || '00');
  }

  function registrar() {
    if (typeof Alpine === 'undefined') return;
    try {
      Alpine.data('calculadora', () => ({
        filas: [{ modo: '+', valor: '', pct: '' }],
        fijados: [],

        get resultado() {
          var acc = 0;
          for (var i = 0; i < this.filas.length; i++) {
            var f = this.filas[i];
            var v = parsearValor(f.valor);
            var pct = parsearPct(f.pct);
            if (f.modo === '+') {
              acc += v;
              acc += acc * pct / 100;
            } else if (f.modo === '-') {
              acc -= v;
              acc -= acc * pct / 100;
            } else if (f.modo === '*') {
              acc *= v;
            } else if (f.modo === '/') {
              acc = v === 0 ? acc : acc / v;
            }
          }
          return acc;
        },

        get totalFijados() {
          var total = 0;
          for (var i = 0; i < this.fijados.length; i++) {
            var f = this.fijados[i];
            total += f.signo === '-' ? -f.valor : f.valor;
          }
          return total;
        },

        onInput(idx, event) {
          var input = event.target;
          var raw = input.value;
          raw = raw.replace(/[^0-9.,-]/g, '');
          var lastComma = raw.lastIndexOf(',');
          var lastDot = raw.lastIndexOf('.');
          var intRaw, decRaw, sep;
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
          var isNeg = intRaw.startsWith('-') ? '-' : '';
          intRaw = intRaw.replace(/-/g, '').replace(/\D/g, '');
          decRaw = decRaw.replace(/\D/g, '').slice(0, 2);
          raw = sep ? isNeg + intRaw + ',' + decRaw : isNeg + intRaw;
          input.value = raw;
          this.filas[idx].valor = raw;
        },

        onBlur(idx, event) {
          var raw = event.target.value;
          var clean = raw.replace(/\./g, '').replace(',', '.');
          var num = parseFloat(clean);
          if (!isNaN(num) && isFinite(num)) {
            var formatted = num.toLocaleString('es-ES', { minimumFractionDigits: 0, maximumFractionDigits: 2 });
            event.target.value = formatted;
            this.filas[idx].valor = formatted;
          }
        },

        onPctInput(idx, event) {
          var input = event.target;
          var raw = input.value;
          raw = raw.replace(/[^0-9.,-]/g, '');
          var lastComma = raw.lastIndexOf(',');
          var lastDot = raw.lastIndexOf('.');
          var intRaw, decRaw, sep;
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
          intRaw = intRaw.replace(/\D/g, '');
          decRaw = decRaw.replace(/\D/g, '').slice(0, 2);
          raw = sep ? intRaw + ',' + decRaw : intRaw;
          input.value = raw;
          this.filas[idx].pct = raw;
        },

        onPctBlur(idx, event) {
          var num = parsearPct(event.target.value);
          this.filas[idx].pct = String(Math.round(num * 100) / 100);
          event.target.value = this.filas[idx].pct;
        },

        añadirFila() {
          this.filas.push({ modo: '+', valor: '', pct: '' });
          this.$nextTick(() => {
            var inputs = this.$el.querySelectorAll('input.calculadora-valor');
            if (inputs.length > 0) inputs[inputs.length - 1].focus();
          });
        },

        quitarFila(idx) {
          if (this.filas.length > 1) {
            this.filas.splice(idx, 1);
          }
        },

        limpiar() {
          this.filas = [{ modo: '+', valor: '', pct: '' }];
          this.fijados = [];
        },

        fijarResultado() {
          if (!this.resultado) return;
          this.fijados.push({ signo: '+', valor: this.resultado });
        },

        cambiarSignoFijado(idx, signo) {
          this.fijados[idx].signo = signo;
        },

        quitarFijado(idx) {
          this.fijados.splice(idx, 1);
        },

        formatearNum(v) {
          return formatearES(v);
        }
      }));
    } catch (e) {
      console.error('calculadora.js: no se pudo registrar el componente Alpine', e);
    }
  }

  if (document.readyState !== 'loading' && typeof Alpine !== 'undefined') {
    registrar();
  } else {
    document.addEventListener('alpine:init', registrar);
  }
})();
