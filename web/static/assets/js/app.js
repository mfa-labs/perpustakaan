// Authenticated app shell: guard, sidebar navigation, flash messages.
// Pages provide their markup inside <template id="page-content"> and call
// App.mount({ title, active, onReady }).
(function (global) {
  'use strict';

  var NAV = {
    admin: [
      { section: 'Utama' },
      { key: 'dashboard', label: 'Dashboard', href: '/app' },
      { key: 'books', label: 'Buku', href: '/app/books' },
      { key: 'digital-books', label: 'Buku Digital', href: '/app/digital-books' },
      { key: 'categories', label: 'Kategori', href: '/app/categories' },
      { key: 'loans', label: 'Peminjaman', href: '/app/loans' },
      { key: 'returns', label: 'Pengembalian', href: '/app/loans/return' },
      { key: 'fines', label: 'Denda', href: '/app/fines' },
      { section: 'Konten' },
      { key: 'guest-books', label: 'Pesan Masuk', href: '/app/guest-books' },
      { key: 'visit-logs', label: 'Log Kunjungan', href: '/app/visit-logs' },
      { key: 'literary-works', label: 'Karya Sastra', href: '/app/literary-works' },
      { key: 'announcements', label: 'Pengumuman', href: '/app/announcements' },
      { section: 'Lainnya' },
      { key: 'users', label: 'Pengguna', href: '/app/users' },
      { key: 'loan-history', label: 'Riwayat Peminjaman', href: '/app/reports/loan-history' },
      { key: 'reports-loans', label: 'Laporan', href: '/app/reports/loans' },
      { key: 'reports-visit', label: 'Laporan Kunjungan', href: '/app/reports/visit' },
      { key: 'settings', label: 'Pengaturan', href: '/app/settings' }
    ],
    pustakawan: [
      { section: 'Utama' },
      { key: 'dashboard', label: 'Dashboard', href: '/app' },
      { key: 'books', label: 'Buku', href: '/app/books' },
      { key: 'digital-books', label: 'Buku Digital', href: '/app/digital-books' },
      { key: 'loans', label: 'Peminjaman', href: '/app/loans' },
      { key: 'returns', label: 'Pengembalian', href: '/app/loans/return' },
      { key: 'fines', label: 'Denda', href: '/app/fines' },
      { section: 'Konten' },
      { key: 'guest-books', label: 'Pesan Masuk', href: '/app/guest-books' },
      { key: 'visit-logs', label: 'Log Kunjungan', href: '/app/visit-logs' },
      { section: 'Lainnya' },
      { key: 'users', label: 'Pengguna', href: '/app/users' },
      { key: 'loan-history', label: 'Riwayat Peminjaman', href: '/app/reports/loan-history' },
      { key: 'reports-loans', label: 'Laporan', href: '/app/reports/loans' },
      { key: 'reports-visit', label: 'Laporan Kunjungan', href: '/app/reports/visit' }
    ],
    siswa: [
      { section: 'Utama' },
      { key: 'dashboard', label: 'Dashboard', href: '/app' },
      { key: 'my-loans', label: 'Peminjaman Saya', href: '/app/my-loans' },
      { key: 'digital-books', label: 'Buku Digital', href: '/app/digital-books' }
    ]
  };

  function escapeHtml(value) {
    return String(value === undefined || value === null ? '' : value)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  var LIBRARY_NAME = 'Perpustakaan';

  function navHtml(role, active) {
    var items = NAV[role] || NAV.siswa;
    return items.map(function (item) {
      if (item.section) {
        return '<p class="mt-4 px-4 pb-1 text-xs font-semibold uppercase tracking-wider text-slate-500">' +
          escapeHtml(item.section) + '</p>';
      }
      var isActive = item.key === active;
      var cls = isActive
        ? 'bg-slate-800 text-white'
        : 'text-slate-300 hover:bg-slate-800 hover:text-white';
      return '<a href="' + item.href + '" class="flex items-center gap-3 rounded-lg px-4 py-2 text-sm font-medium ' +
        cls + '">' + escapeHtml(item.label) + '</a>';
    }).join('');
  }

  function shellHtml(user, opts) {
    var roleLabel = user.role ? user.role.charAt(0).toUpperCase() + user.role.slice(1) : '';
    return '' +
      '<div x-data="{ open: false }" class="min-h-screen bg-slate-100 lg:flex">' +
        '<div x-show="open" x-cloak @click="open = false" class="fixed inset-0 z-40 bg-slate-900/50 lg:hidden"></div>' +
        '<aside :class="open ? \'fixed inset-y-0 left-0 z-50\' : \'hidden\'" class="w-64 shrink-0 bg-slate-900 lg:!flex lg:flex-col">' +
          '<div class="flex items-center gap-3 border-b border-slate-800 px-6 py-5">' +
            '<div class="flex h-10 w-10 items-center justify-center rounded-lg bg-emerald-500 text-lg font-bold text-white">P</div>' +
            '<div>' +
              '<p class="text-sm font-semibold text-white">' + escapeHtml(LIBRARY_NAME) + '</p>' +
              '<p class="text-xs text-slate-400">' + escapeHtml(roleLabel) + '</p>' +
            '</div>' +
          '</div>' +
          '<nav class="flex-1 space-y-1 overflow-y-auto px-3 py-4">' + navHtml(user.role, opts.active) + '</nav>' +
          '<div class="border-t border-slate-800 px-3 py-4">' +
            '<a href="/ganti-password" class="block rounded-lg px-4 py-2 text-sm font-medium text-slate-300 hover:bg-slate-800 hover:text-white">Ganti Password</a>' +
            '<button type="button" onclick="App.logout()" class="mt-1 block w-full rounded-lg px-4 py-2 text-left text-sm font-medium text-rose-300 hover:bg-slate-800 hover:text-rose-200">Keluar</button>' +
          '</div>' +
        '</aside>' +
        '<div class="flex min-w-0 flex-1 flex-col">' +
          '<header class="flex items-center gap-3 border-b border-slate-200 bg-white px-4 py-3 lg:hidden">' +
            '<button type="button" @click="open = !open" class="rounded-lg border border-slate-300 p-2 text-slate-600">&#9776;</button>' +
            '<span class="text-sm font-semibold">' + escapeHtml(opts.title || '') + '</span>' +
          '</header>' +
          '<main class="mx-auto w-full max-w-6xl flex-1 px-4 py-6 lg:px-8">' +
            '<div class="mb-6 hidden items-center justify-between lg:flex">' +
              '<h1 class="text-2xl font-bold text-slate-900">' + escapeHtml(opts.title || '') + '</h1>' +
              '<span class="text-sm text-slate-500">' + escapeHtml(user.name || '') + '</span>' +
            '</div>' +
            '<div id="flash"></div>' +
            '<div id="content"></div>' +
          '</main>' +
        '</div>' +
      '</div>';
  }

  function flash(message, type) {
    var host = document.getElementById('flash');
    if (!host) return;
    var styles = type === 'error'
      ? 'border-rose-200 bg-rose-50 text-rose-700'
      : 'border-emerald-200 bg-emerald-50 text-emerald-700';
    host.innerHTML = '<div class="mb-4 rounded-lg border px-4 py-3 text-sm ' + styles + '">' +
      escapeHtml(message) + '</div>';
    global.setTimeout(function () { host.innerHTML = ''; }, 5000);
  }

  var App = {
    user: null,
    escapeHtml: escapeHtml,
    flash: flash,
    nav: NAV,

    mount: function (opts) {
      opts = opts || {};
      return api.get('/api/auth/me').then(function (user) {
        App.user = user;
        var tpl = document.getElementById('page-content');
        var content = tpl ? tpl.innerHTML : '';
        document.body.innerHTML = shellHtml(user, opts);
        var target = document.getElementById('content');
        if (target) target.innerHTML = content;
        if (global.Alpine && target) global.Alpine.initTree(target);
        if (typeof opts.onReady === 'function') opts.onReady(user, target);
        return user;
      }).catch(function (err) {
        if (err && (err.status === 401 || err.status === 403)) {
          global.location.href = '/login';
          return null;
        }
        throw err;
      });
    },

    logout: function () {
      api.post('/api/auth/logout').catch(function () {}).then(function () {
        api.setToken(null);
        global.location.href = '/login';
      });
    }
  };

  global.App = App;
})(window);
