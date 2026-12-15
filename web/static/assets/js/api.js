// Minimal JSON API client. Holds the bearer token in memory and mirrors it to
// localStorage so a page reload keeps the session.
(function (global) {
  'use strict';

  var TOKEN_KEY = 'perpus_token';
  var token = global.localStorage ? global.localStorage.getItem(TOKEN_KEY) : null;

  function setToken(value) {
    token = value || null;
    if (!global.localStorage) return;
    if (token) global.localStorage.setItem(TOKEN_KEY, token);
    else global.localStorage.removeItem(TOKEN_KEY);
  }

  function getToken() { return token; }

  // APIError carries the HTTP status plus parsed body so callers can render
  // validation errors (422) or react to auth failures (401/403).
  function APIError(status, body) {
    var err = new Error((body && body.message) || 'Permintaan gagal');
    err.status = status;
    err.body = body || {};
    err.errors = (body && body.errors) || {};
    return err;
  }

  function request(method, url, body, options) {
    options = options || {};
    var headers = {};
    if (token) headers['Authorization'] = 'Bearer ' + token;

    var payload;
    if (body instanceof FormData) {
      payload = body;
    } else if (body !== undefined && body !== null) {
      headers['Content-Type'] = 'application/json';
      payload = JSON.stringify(body);
    }

    return fetch(url, {
      method: method,
      headers: headers,
      body: payload,
      credentials: 'same-origin'
    }).then(function (res) {
      var isJSON = (res.headers.get('content-type') || '').indexOf('application/json') !== -1;
      return (isJSON ? res.json().catch(function () { return null; }) : res.text().then(function (t) {
        return t ? { message: t } : null;
      })).then(function (parsed) {
        if (!res.ok) {
          if (res.status === 401) setToken(null);
          throw APIError(res.status, parsed);
        }
        return parsed;
      });
    });
  }

  function query(params) {
    var usp = new URLSearchParams();
    Object.keys(params || {}).forEach(function (key) {
      var value = params[key];
      if (value === undefined || value === null || value === '') return;
      usp.append(key, value);
    });
    var qs = usp.toString();
    return qs ? '?' + qs : '';
  }

  function formatRupiah(value) {
    var n = Number(value) || 0;
    return 'Rp ' + n.toLocaleString('id-ID');
  }

  function formatDate(value) {
    if (!value) return '-';
    var d = new Date(value.length <= 10 ? value + 'T00:00:00Z' : value);
    if (isNaN(d.getTime())) return value;
    return d.toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' });
  }

  var api = {
    setToken: setToken,
    getToken: getToken,
    query: query,
    formatRupiah: formatRupiah,
    formatDate: formatDate,
    get: function (url, params) { return request('GET', url + query(params)); },
    post: function (url, body) { return request('POST', url, body); },
    put: function (url, body) { return request('PUT', url, body); },
    del: function (url) { return request('DELETE', url); },
    request: request,
    blob: function (url) {
      var headers = {};
      if (token) headers['Authorization'] = 'Bearer ' + token;
      return fetch(url, { headers: headers, credentials: 'same-origin' }).then(function (res) {
        if (!res.ok) {
          return res.json().catch(function () { return null; }).then(function (parsed) {
            throw APIError(res.status, parsed);
          });
        }
        return res.blob();
      });
    },
    blobUrl: function (url) {
      return api.blob(url).then(function (blob) {
        return URL.createObjectURL(blob);
      });
    }
  };

  global.api = api;
})(window);
