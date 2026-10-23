// SearchSelect — a small select2-style picker built on plain DOM APIs.
// It is intentionally not an Alpine component so callers can populate it with
// options asynchronously, after the surrounding page has mounted.
//
//   var picker = new SearchSelect(hostEl, { multiple: true, placeholder: 'Cari…' });
//   picker.setOptions([{ id: 1, label: 'Buku', hint: 'Pengarang' }]);
//   picker.getValue();   // id (single) or [ids] (multiple)
(function (global) {
  'use strict';

  function esc(value) {
    return global.App && App.escapeHtml ? App.escapeHtml(value) : String(value == null ? '' : value);
  }

  function SearchSelect(host, config) {
    config = config || {};
    this.host = host;
    this.multiple = !!config.multiple;
    this.placeholder = config.placeholder || 'Pilih…';
    this.searchPlaceholder = config.searchPlaceholder || 'Cari…';
    this.onChange = config.onChange;
    this.options = [];
    this.selected = this.multiple ? [] : null;
    this.open = false;
    this.query = '';

    this._build();
    this._bindGlobal();
  }

  SearchSelect.prototype._build = function () {
    this.host.classList.add('relative');
    this.host.innerHTML =
      '<button type="button" data-role="trigger" ' +
        'class="flex min-h-[2.75rem] w-full items-center justify-between gap-2 rounded-lg border border-slate-300 bg-white px-3 py-2 text-left text-sm focus:border-emerald-500 focus:outline-none focus:ring-1 focus:ring-emerald-500">' +
        '<span data-role="value" class="flex flex-1 flex-wrap items-center gap-1"></span>' +
        '<span class="shrink-0 text-slate-400">&#9662;</span>' +
      '</button>' +
      '<div data-role="panel" class="absolute left-0 right-0 z-30 mt-1 hidden overflow-hidden rounded-lg border border-slate-200 bg-white shadow-lg">' +
        '<div class="border-b border-slate-100 p-2">' +
          '<input data-role="search" type="text" autocomplete="off" placeholder="' + esc(this.searchPlaceholder) + '" ' +
            'class="w-full rounded-md border border-slate-200 px-2 py-1.5 text-sm focus:border-emerald-500 focus:outline-none">' +
        '</div>' +
        '<ul data-role="list" class="max-h-64 overflow-y-auto p-1"></ul>' +
        '<p data-role="empty" class="hidden px-3 py-6 text-center text-sm text-slate-400">Tidak ditemukan.</p>' +
        '<div class="flex items-center justify-between border-t border-slate-100 px-3 py-2">' +
          '<span data-role="count" class="text-xs text-slate-400"></span>' +
          '<button type="button" data-role="clear" class="text-xs font-medium text-rose-600 hover:underline">Bersihkan</button>' +
        '</div>' +
      '</div>';

    this.trigger = this.host.querySelector('[data-role="trigger"]');
    this.valueHost = this.host.querySelector('[data-role="value"]');
    this.panel = this.host.querySelector('[data-role="panel"]');
    this.searchInput = this.host.querySelector('[data-role="search"]');
    this.list = this.host.querySelector('[data-role="list"]');
    this.empty = this.host.querySelector('[data-role="empty"]');
    this.countLabel = this.host.querySelector('[data-role="count"]');

    this.trigger.addEventListener('click', this._toggle.bind(this));
    this.searchInput.addEventListener('input', this._onSearch.bind(this));
    this.list.addEventListener('click', this._onListClick.bind(this));
    this.host.querySelector('[data-role="clear"]').addEventListener('click', this._clear.bind(this));

    this._renderValue();
    this._renderList();
  };

  SearchSelect.prototype._bindGlobal = function () {
    var self = this;
    this._onDocumentClick = function (event) {
      if (!self.open) return;
      if (!self.host.contains(event.target)) self.close();
    };
    this._onKeydown = function (event) {
      if (event.key === 'Escape' && self.open) self.close();
    };
    document.addEventListener('click', this._onDocumentClick);
    document.addEventListener('keydown', this._onKeydown);
  };

  // destroy removes the global listeners; call it if the host is torn down.
  SearchSelect.prototype.destroy = function () {
    document.removeEventListener('click', this._onDocumentClick);
    document.removeEventListener('keydown', this._onKeydown);
  };

  SearchSelect.prototype.setOptions = function (options) {
    this.options = (options || []).map(function (option) {
      return {
        id: option.id,
        label: option.label == null ? String(option.id) : String(option.label),
        hint: option.hint == null ? '' : String(option.hint),
        search: option.search || ''
      };
    });

    // Drop selections whose option disappeared.
    var available = {};
    this.options.forEach(function (option) { available[String(option.id)] = true; });
    if (this.multiple) {
      this.selected = this.selected.filter(function (id) { return available[String(id)]; });
    } else if (this.selected !== null && !available[String(this.selected)]) {
      this.selected = null;
    }

    this._renderValue();
    this._renderList();
  };

  SearchSelect.prototype.getValue = function () {
    return this.multiple ? this.selected.slice() : this.selected;
  };

  // labelFor returns the display label for an option id.
  SearchSelect.prototype.labelFor = function (id) {
    return this._labelFor(id);
  };

  SearchSelect.prototype.setValue = function (value) {
    if (this.multiple) {
      this.selected = (Array.isArray(value) ? value : []).slice();
    } else {
      this.selected = value === undefined || value === null ? null : value;
    }
    this._renderValue();
    this._renderList();
  };

  SearchSelect.prototype.openPanel = function () {
    this.open = true;
    this.panel.classList.remove('hidden');
    this.searchInput.focus();
  };

  SearchSelect.prototype.close = function () {
    this.open = false;
    this.panel.classList.add('hidden');
    this.query = '';
    this.searchInput.value = '';
    this._renderList();
  };

  SearchSelect.prototype._toggle = function () {
    if (this.open) this.close();
    else this.openPanel();
  };

  SearchSelect.prototype._onSearch = function (event) {
    this.query = event.target.value;
    this._renderList();
  };

  SearchSelect.prototype._clear = function (event) {
    if (event) event.stopPropagation();
    this.selected = this.multiple ? [] : null;
    this._renderValue();
    this._renderList();
    this._emit();
  };

  SearchSelect.prototype._isSelected = function (id) {
    if (this.multiple) {
      return this.selected.some(function (value) { return String(value) === String(id); });
    }
    return String(this.selected) === String(id);
  };

  SearchSelect.prototype._onListClick = function (event) {
    var button = event.target.closest('[data-id]');
    if (!button || !this.list.contains(button)) return;
    var id = button.getAttribute('data-id');
    var option = this.options.filter(function (item) { return String(item.id) === id; })[0];
    if (!option) return;

    if (this.multiple) {
      if (this._isSelected(option.id)) {
        this.selected = this.selected.filter(function (value) { return String(value) !== String(option.id); });
      } else {
        this.selected.push(option.id);
      }
    } else {
      this.selected = option.id;
    }

    this._renderValue();
    this._renderList();
    this._emit();
    if (!this.multiple) this.close();
  };

  SearchSelect.prototype._emit = function () {
    if (typeof this.onChange === 'function') this.onChange(this.getValue());
  };

  SearchSelect.prototype._matches = function (option) {
    if (!this.query) return true;
    var haystack = (option.label + ' ' + option.hint + ' ' + option.search).toLowerCase();
    return haystack.indexOf(this.query.toLowerCase()) !== -1;
  };

  SearchSelect.prototype._labelFor = function (id) {
    var option = this.options.filter(function (item) { return String(item.id) === String(id); })[0];
    return option ? option.label : String(id);
  };

  SearchSelect.prototype._renderValue = function () {
    if (this.multiple) {
      if (!this.selected.length) {
        this.valueHost.innerHTML = '<span class="text-slate-400">' + esc(this.placeholder) + '</span>';
        return;
      }
      this.valueHost.innerHTML = this.selected.map(function (id) {
        return '<span class="inline-flex items-center gap-1 rounded-full bg-emerald-50 px-2 py-0.5 text-xs font-medium text-emerald-700">' +
          esc(this._labelFor(id)) +
          '<button type="button" data-remove="' + esc(id) + '" class="text-emerald-700/70 hover:text-emerald-900">&times;</button></span>';
      }, this).join('');
      var self = this;
      this.valueHost.querySelectorAll('[data-remove]').forEach(function (button) {
        button.addEventListener('click', function (event) {
          event.stopPropagation();
          var id = button.getAttribute('data-remove');
          self.selected = self.selected.filter(function (value) { return String(value) !== id; });
          self._renderValue();
          self._renderList();
          self._emit();
        });
      });
      return;
    }

    if (this.selected === null || this.selected === undefined) {
      this.valueHost.innerHTML = '<span class="text-slate-400">' + esc(this.placeholder) + '</span>';
    } else {
      this.valueHost.innerHTML = '<span class="truncate text-slate-700">' + esc(this._labelFor(this.selected)) + '</span>';
    }
  };

  SearchSelect.prototype._renderList = function () {
    var self = this;
    var shown = this.options.filter(function (option) { return self._matches(option); });

    this.empty.classList.toggle('hidden', shown.length > 0);
    this.countLabel.textContent = shown.length + ' pilihan';

    this.list.innerHTML = shown.map(function (option) {
      var active = self._isSelected(option.id);
      return '<li>' +
        '<button type="button" data-id="' + esc(option.id) + '" ' +
          'class="flex w-full items-start gap-2 rounded-md px-2 py-2 text-left hover:bg-slate-50 ' +
          (active ? 'bg-emerald-50/60' : '') + '">' +
          '<span class="flex-1">' +
            '<span class="block text-sm text-slate-700">' + esc(option.label) + '</span>' +
            (option.hint ? '<span class="block text-xs text-slate-400">' + esc(option.hint) + '</span>' : '') +
          '</span>' +
          '<span class="mt-0.5 shrink-0 text-emerald-600 ' + (active ? '' : 'invisible') + '">&#10003;</span>' +
        '</button></li>';
    }).join('');
  };

  global.SearchSelect = SearchSelect;
})(window);
