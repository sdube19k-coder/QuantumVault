const test = require('node:test');
const assert = require('node:assert/strict');
const vm = require('node:vm');
const fs = require('node:fs');

test('admin credentials stay on loopback and redirects are blocked', async () => {
  const requests = [];
  const context = vm.createContext({
    location: {hash: ''},
    localStorage: {getItem: () => 'https://public.example'},
    sessionStorage: {removeItem() {}},
    fetch: async (url, opts) => {
      requests.push({url, opts});
      return {ok:true, json:async () => ({})};
    }
  });
  const source = fs.readFileSync(__dirname + '/app.js','utf8');
  vm.runInContext(source.replace(/render\(\);\s*$/, ''),context);
  await vm.runInContext("adminToken='test'; api('/api/public/config')",context);
  await vm.runInContext("api('/api/admin/overview')",context);
  assert.equal(requests[0].opts.headers.Authorization, undefined);
  assert.equal(requests[1].url, 'http://127.0.0.1:8080/api/admin/overview');
  assert.equal(requests[1].opts.headers.Authorization, 'Bearer test');
  assert.equal(requests[1].opts.redirect,'error');
});
