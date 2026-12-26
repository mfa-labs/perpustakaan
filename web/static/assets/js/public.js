// Public site shell: navbar, footer, and page-view beacons.
(function (global) {
  'use strict';

  var LINKS = [
    { key: 'katalog', label: 'Katalog', href: '/katalog' },
    { key: 'digital-books', label: 'Buku Digital', href: '/buku-digital' },
    { key: 'literary', label: 'Pojok Literasi', href: '/pojok-literasi' },
    { key: 'statistik', label: 'Statistik', href: '/statistik' },
    { key: 'announcements', label: 'Pengumuman', href: '/pengumuman' },
    { key: 'sop', label: 'SOP', href: '/sop' },
    { key: 'profil', label: 'Profil', href: '/profil' },
    { key: 'struktur', label: 'Struktur', href: '/struktur-organisasi' },
    { key: 'faq', label: 'FAQ', href: '/faq' },
    { key: 'contact', label: 'Hubungi Kami', href: '/hubungi-kami' }
  ];

  function linkHtml(link, active) {
    var cls = link.key === active
      ? 'rounded-full bg-emerald-50 px-3 py-1.5 font-semibold text-emerald-700'
      : 'rounded-full px-3 py-1.5 text-slate-600 hover:bg-slate-100 hover:text-emerald-700';
    return '<a href="' + link.href + '" class="text-sm transition ' + cls + '">' + App.escapeHtml(link.label) + '</a>';
  }

  function footerLinkHtml(link) {
    return '<li><a href="' + link.href + '" class="text-sm text-slate-400 transition hover:text-emerald-400">' +
      App.escapeHtml(link.label) + '</a></li>';
  }

  function shellHtml(settings, active) {
    var name = settings && settings.library_name ? settings.library_name : 'Perpustakaan';
    var school = settings && settings.school_name ? settings.school_name : '';
    var address = settings ? settings.address || '' : '';
    var phone = settings ? settings.phone || '' : '';
    var email = settings ? settings.email || '' : '';
    var weekday = settings ? settings.opening_hours_weekday || '' : '';
    var saturday = settings ? settings.opening_hours_saturday || '' : '';

    return '' +
      '<div x-data="{ open: false }" class="flex min-h-screen flex-col bg-slate-50">' +
        '<header class="sticky top-0 z-40 border-b border-slate-200 bg-white/90 backdrop-blur">' +
          '<div class="mx-auto flex max-w-6xl items-center justify-between gap-4 px-4 py-3">' +
            '<a href="/" class="flex items-center gap-3">' +
              '<span class="flex h-10 w-10 items-center justify-center rounded-xl bg-gradient-to-br from-emerald-500 to-teal-500 text-lg font-bold text-white shadow-sm">P</span>' +
              '<span class="leading-tight"><span class="block text-sm font-semibold text-slate-900">' + App.escapeHtml(name) + '</span>' +
              '<span class="block text-xs text-slate-400">' + App.escapeHtml(school) + '</span></span>' +
            '</a>' +
            '<nav class="hidden items-center gap-1 xl:flex">' +
              LINKS.map(function (link) { return linkHtml(link, active); }).join('') +
              '<a href="/login" class="ml-2 rounded-lg bg-emerald-600 px-4 py-2 text-sm font-semibold text-white shadow-sm transition hover:bg-emerald-700">Masuk</a>' +
            '</nav>' +
            '<button type="button" @click="open = !open" aria-label="Buka menu" class="rounded-lg border border-slate-300 p-2 text-slate-600 xl:hidden">' +
              '<svg class="h-5 w-5" fill="none" stroke="currentColor" stroke-width="1.8" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M4 6h16M4 12h16M4 18h16"/></svg>' +
            '</button>' +
          '</div>' +
          '<nav x-show="open" x-cloak class="border-t border-slate-200 bg-white px-4 py-3 xl:hidden">' +
            '<div class="flex flex-col items-start gap-2">' +
              LINKS.map(function (link) { return linkHtml(link, active); }).join('') +
              '<a href="/login" class="mt-1 rounded-lg bg-emerald-600 px-4 py-2 text-sm font-semibold text-white">Masuk</a>' +
            '</div>' +
          '</nav>' +
        '</header>' +
        '<main class="mx-auto w-full max-w-6xl flex-1 px-4 py-8" id="content"></main>' +
        '<footer class="bg-slate-900 text-slate-300">' +
          '<div class="mx-auto grid max-w-6xl gap-8 px-4 py-12 sm:grid-cols-2 lg:grid-cols-4">' +
            '<div>' +
              '<div class="flex items-center gap-3">' +
                '<span class="flex h-10 w-10 items-center justify-center rounded-xl bg-gradient-to-br from-emerald-500 to-teal-500 text-lg font-bold text-white">P</span>' +
                '<span class="text-sm font-semibold text-white">' + App.escapeHtml(name) + '</span>' +
              '</div>' +
              '<p class="mt-4 text-sm leading-relaxed text-slate-400">Perpustakaan digital sekolah — jelajahi koleksi, karya siswa, dan layanan perpustakaan.</p>' +
              (address ? '<p class="mt-3 text-sm text-slate-400">' + App.escapeHtml(address) + '</p>' : '') +
            '</div>' +
            '<div><p class="text-sm font-semibold text-white">Navigasi</p>' +
              '<ul class="mt-4 space-y-2">' + LINKS.map(footerLinkHtml).join('') + '</ul></div>' +
            '<div><p class="text-sm font-semibold text-white">Jam Buka</p>' +
              '<ul class="mt-4 space-y-2 text-sm text-slate-400">' +
                '<li class="flex justify-between gap-4"><span>Senin - Jumat</span><span class="text-slate-300">' + App.escapeHtml(weekday) + '</span></li>' +
                '<li class="flex justify-between gap-4"><span>Sabtu</span><span class="text-slate-300">' + App.escapeHtml(saturday) + '</span></li>' +
              '</ul></div>' +
            '<div><p class="text-sm font-semibold text-white">Kontak</p>' +
              '<ul class="mt-4 space-y-2 text-sm text-slate-400">' +
                '<li>' + App.escapeHtml(phone) + '</li>' +
                '<li>' + App.escapeHtml(email) + '</li>' +
                '<li><a href="/log-kunjungan" class="font-medium text-emerald-400 transition hover:text-emerald-300">Log Kunjungan</a></li>' +
              '</ul></div>' +
          '</div>' +
          '<div class="border-t border-slate-800">' +
            '<div class="mx-auto flex max-w-6xl flex-col items-center justify-between gap-2 px-4 py-5 text-xs text-slate-500 sm:flex-row">' +
              '<span>&copy; ' + new Date().getFullYear() + ' ' + App.escapeHtml(name) + '. Hak cipta dilindungi.</span>' +
              '<a href="/statistik" class="transition hover:text-emerald-400">Statistik Perpustakaan</a>' +
            '</div>' +
          '</div>' +
        '</footer>' +
      '</div>';
  }

  function recordVisit() {
    if (!global.location.pathname || global.location.pathname.indexOf('/app') === 0) return;
    api.post('/api/page-visits', { path: global.location.pathname }).catch(function () {});
  }

  var Public = {
    settings: null,
    mount: function (opts) {
      opts = opts || {};
      return api.get('/api/public/contact-info').then(function (settings) {
        Public.settings = settings || {};
        var tpl = document.getElementById('page-content');
        var content = tpl ? tpl.innerHTML : '';
        document.body.innerHTML = shellHtml(Public.settings, opts.active);
        var target = document.getElementById('content');
        if (target) target.innerHTML = content;
        if (global.Alpine && target) global.Alpine.initTree(target);
        if (typeof opts.onReady === 'function') opts.onReady(Public.settings, target);
        recordVisit();
        return settings;
      }).catch(function (err) {
        App.flash(ui.firstError(err), 'error');
      });
    }
  };

  global.Public = Public;
})(window);
