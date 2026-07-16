document.addEventListener('alpine:init', () => {
  Alpine.directive('currency', (el, { modifiers }, { cleanup }) => {
    const locale = modifiers[0] || 'es-ES';

    const normalize = value => {
      const original = String(value ?? '');
      const negativo = original.trim().startsWith('-');
      let v = original.replace(/,/g, '.').replace(/[^0-9.]/g, '');
      const lastDot = v.lastIndexOf('.');
      if (lastDot >= 0) {
        v = v.substring(0, lastDot).replace(/\./g, '') + v.substring(lastDot);
      }
      const parts = v.split('.');
      if (parts.length === 2 && parts[1].length > 2) {
        v = parts[0] + '.' + parts[1].substring(0, 2);
      }
      if (!v) return negativo ? '-' : v;
      return (negativo ? '-' : '') + v;
    };

    const format = raw => {
      const normalized = normalize(raw);
      if (!normalized || isNaN(parseFloat(normalized))) return String(raw ?? '');
      return parseFloat(normalized).toLocaleString(locale, {
        minimumFractionDigits: 2,
        maximumFractionDigits: 2
      });
    };

    const onInput = () => {
      const v = normalize(el.value);
      el.dataset.raw = v;
      el.value = v;
    };

    const onBlur = () => {
      const raw = el.dataset.raw;
      if (raw) el.value = format(raw);
    };

    const onFocus = () => {
      if (el.dataset.raw !== undefined) {
        el.value = el.dataset.raw;
      }
    };

    const onHistorySync = event => {
      if (!el.name || !event.detail?.registro) return;
      const raw = String(event.detail.registro[el.name] ?? '');
      el.dataset.raw = raw;
      el.value = format(raw);
    };

    el.addEventListener('input', onInput);
    el.addEventListener('blur', onBlur);
    el.addEventListener('focus', onFocus);
    window.addEventListener('baseaccess-currency-sync', onHistorySync);

    if (el.value) onBlur();

    cleanup(() => {
      el.removeEventListener('input', onInput);
      el.removeEventListener('blur', onBlur);
      el.removeEventListener('focus', onFocus);
      window.removeEventListener('baseaccess-currency-sync', onHistorySync);
    });
  });
});
