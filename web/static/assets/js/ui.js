// Shared UI helpers for list/table pages: validation error extraction,
// pagination rendering and small formatting utilities.
(function (global) {
  'use strict';

  function errors(err) {
    if (err && err.errors) {
      return Object.keys(err.errors).map(function (key) { return err.errors[key][0]; });
    }
    return [err && err.message ? err.message : 'Terjadi kesalahan.'];
  }

  function firstError(err) {
    return errors(err)[0];
  }

  function el(id) { return document.getElementById(id); }

  function setHtml(id, html) {
    var node = el(id);
    if (node) node.innerHTML = html;
  }

  function pagination(meta, onPage) {
    if (!meta || !meta.last_page || meta.last_page <= 1) return '';
    var html = '<nav class="mt-4 flex items-center justify-between text-sm">' +
      '<span class="text-slate-500">Total ' + meta.total + '</span><div class="flex gap-1">';
    var start = Math.max(1, meta.page - 2);
    var end = Math.min(meta.last_page, start + 4);
    if (start > 1) {
      html += pageButton(1, false, onPage);
    }
    for (var p = start; p <= end; p++) {
      html += pageButton(p, p === meta.page, onPage);
    }
    if (end < meta.last_page) {
      html += pageButton(meta.last_page, false, onPage);
    }
    return html + '</div></nav>';
  }

  function pageButton(page, active, onPage) {
    var cls = active
      ? 'rounded-md bg-slate-900 px-3 py-1 font-medium text-white'
      : 'rounded-md border border-slate-300 px-3 py-1 text-slate-600 hover:bg-slate-100';
    return '<button type="button" data-page="' + page + '" class="' + cls + '">' + page + '</button>';
  }

  // bindPagination wires clicks on the rendered pagination into onPage.
  function bindPagination(container, onPage) {
    if (!container) return;
    container.querySelectorAll('button[data-page]').forEach(function (button) {
      button.addEventListener('click', function () {
        onPage(parseInt(button.getAttribute('data-page'), 10));
      });
    });
  }

  function badge(text, tone) {
    var tones = {
      green: 'bg-emerald-100 text-emerald-700',
      red: 'bg-rose-100 text-rose-700',
      amber: 'bg-amber-100 text-amber-700',
      slate: 'bg-slate-100 text-slate-600',
      blue: 'bg-blue-100 text-blue-700'
    };
    return '<span class="inline-flex rounded-full px-2 py-0.5 text-xs font-medium ' +
      (tones[tone] || tones.slate) + '">' + App.escapeHtml(text) + '</span>';
  }

  global.ui = {
    errors: errors,
    firstError: firstError,
    el: el,
    setHtml: setHtml,
    pagination: pagination,
    bindPagination: bindPagination,
    badge: badge
  };
})(window);
