// Shared scaffolding for report pages: filter bar, stats, table and pagination.
(function (global) {
  'use strict';

  // mount wires a report page.
  // config: { endpoint, filters[], initialParams{}, render(data) -> {stats, table} }
  function mount(config) {
    var params = Object.assign({ page: 1, per_page: 15 }, config.initialParams || {});
    var filters = config.filters || [];

    var filterHost = ui.el('filters');
    if (filterHost && filters.length) {
      filterHost.innerHTML = filters.map(filterHtml).join('');
      filters.forEach(function (filter) {
        var node = document.getElementById('f-' + filter.name);
        if (!node) return;
        var handler = function () {
          params[filter.name] = node.value;
          params.page = 1;
          load();
        };
        if (filter.type === 'text') {
          var debounce;
          node.addEventListener('input', function () {
            clearTimeout(debounce);
            debounce = setTimeout(handler, 250);
          });
        } else {
          node.addEventListener('change', handler);
        }
      });
    }

    function load() {
      return api.get(config.endpoint, params).then(function (data) {
        var output = config.render(data) || {};
        ui.setHtml('stats', output.stats || '');
        ui.setHtml('table', output.table || '');
        ui.setHtml('pagination', output.meta ? ui.pagination(output.meta) : (data.meta ? ui.pagination(data.meta) : ''));
        ui.bindPagination(ui.el('pagination'), function (page) {
          params.page = page;
          load();
        });
        if (typeof config.afterRender === 'function') config.afterRender(data);
      }).catch(function (err) {
        App.flash(ui.firstError(err), 'error');
      });
    }

    load();
  }

  function filterHtml(filter) {
    if (filter.type === 'select') {
      return '<select id="f-' + filter.name + '" class="rounded-lg border border-slate-300 px-3 py-2 text-sm">' +
        filter.options.map(function (option) {
          return '<option value="' + App.escapeHtml(option.value) + '">' + App.escapeHtml(option.label) + '</option>';
        }).join('') + '</select>';
    }
    var type = filter.type === 'date' ? 'date' : (filter.type === 'search' ? 'search' : 'text');
    return '<input id="f-' + filter.name + '" type="' + type + '" placeholder="' + App.escapeHtml(filter.placeholder || '') +
      '" class="rounded-lg border border-slate-300 px-3 py-2 text-sm' + (type === 'search' ? ' min-w-48 flex-1' : '') + '">';
  }

  function statCards(items) {
    return '<div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">' + items.map(function (item) {
      return '<div class="rounded-xl bg-white p-5 shadow-sm">' +
        '<p class="text-xs font-medium uppercase tracking-wide text-slate-400">' + App.escapeHtml(item.label) + '</p>' +
        '<p class="mt-2 text-2xl font-bold text-slate-900">' + item.value + '</p></div>';
    }).join('') + '</div>';
  }

  function table(columns, rows) {
    var head = columns.map(function (column, index) {
      var align = index === columns.length - 1 ? ' text-right' : '';
      return '<th class="px-4 py-3' + align + '">' + App.escapeHtml(column) + '</th>';
    }).join('');
    var body = rows.length
      ? rows.map(function (row) {
          return '<tr>' + row.map(function (cell, index) {
            var align = index === columns.length - 1 ? ' text-right' : '';
            return '<td class="px-4 py-3 text-slate-600' + align + '">' + cell + '</td>';
          }).join('') + '</tr>';
        }).join('')
      : '<tr><td colspan="' + columns.length + '" class="px-4 py-8 text-center text-slate-400">Belum ada data.</td></tr>';

    return '<div class="overflow-x-auto"><table class="w-full text-left text-sm">' +
      '<thead class="bg-slate-50 text-xs uppercase tracking-wide text-slate-500"><tr>' + head + '</tr></thead>' +
      '<tbody class="divide-y divide-slate-100">' + body + '</tbody></table></div>';
  }

  function exportLink(endpoint, params) {
    return endpoint + api.query(params);
  }

  global.reports = { mount: mount, statCards: statCards, table: table, exportLink: exportLink };
})(window);
