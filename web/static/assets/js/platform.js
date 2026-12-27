// Minimal JSON client for the platform admin panel. Uses its own localStorage
// key so it never collides with a tenant session token.
(function (global) {
  'use strict';

  var TOKEN_KEY = 'perpus_platform_token';
  var token = global.localStorage ? global.localStorage.getItem(TOKEN_KEY) : null;

  function setToken(value) {
    token = value || null;
    if (!global.localStorage) return;
    if (token) global.localStorage.setItem(TOKEN_KEY, token);
    else global.localStorage.removeItem(TOKEN_KEY);
  }

  function getToken() { return token; }

  function APIError(status, body) {
    var err = new Error((body && body.message) || 'Permintaan gagal');
    err.status = status;
    err.body = body || {};
    err.errors = (body && body.errors) || {};
    return err;
  }

  function request(method, url, body) {
    var headers = {};
    if (token) headers['Authorization'] = 'Bearer ' + token;
    var payload;
    if (body !== undefined && body !== null) {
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

  global.platformApi = {
    setToken: setToken,
    getToken: getToken,
    get: function (url) { return request('GET', url); },
    post: function (url, body) { return request('POST', url, body); },
    put: function (url, body) { return request('PUT', url, body); },
    del: function (url) { return request('DELETE', url); }
  };
})(window);
