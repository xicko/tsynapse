import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { test } from 'node:test';
import { createContext, runInContext } from 'node:vm';

import { checkMapOnPhones, workerPath, workerText } from './phone-map.mjs';

const { transformer } = createRequire(import.meta.url)('../metro.config.js');
const { transform } = createRequire(import.meta.url)(transformer.babelTransformerPath);

async function valueFor(customTransformOptions) {
  const { ast } = await transform({
    filename: workerPath,
    src: workerText,
    plugins: [],
    options: {
      customTransformOptions,
      dev: false,
      platform: 'web',
      projectRoot: new URL('..', import.meta.url).pathname,
      publicPath: '/',
    },
  });
  const [{ init }] = ast.program.body.at(-1).declarations;
  return init.right;
}

test('the page of a phone carries the worker of the map, and the web build does not', async () => {
  const onPhone = await valueFor({ dom: 'map-view.tsx' });
  assert.equal(onPhone.type, 'StringLiteral');
  assert.ok(onPhone.value === workerText);
  const onTheWeb = await valueFor({});
  assert.notEqual(onTheWeb.type, 'StringLiteral');
});

test('the worker of the map starts with nothing but what a worker has', () => {
  const handlers = [];
  class WorkerGlobalScope {
    addEventListener = (type) => handlers.push(type);
    location = { href: 'blob:' };
  }
  class MessageChannel {
    port1 = {};
    port2 = {};
  }
  const self = new WorkerGlobalScope();
  const ofWorker = { self, WorkerGlobalScope, MessageChannel, performance, URL, TextDecoder };
  runInContext(workerText, createContext(ofWorker));
  assert.ok(handlers.includes('message'));
});

test('a page whose map lacks the worker, or has another one, stops the release', () => {
  const page = (worker) => `const a='maplibregl-canvas',b=${JSON.stringify(worker)};`;
  checkMapOnPhones(['const other=1;', page(workerText)]);
  assert.throws(() => checkMapOnPhones([page('')]), /would not start on a phone/);
  assert.throws(() => checkMapOnPhones([page(`${workerText}m()`)]), /would not start on a phone/);
  assert.throws(() => checkMapOnPhones([page(workerText), page('')]), /would not start/);
  assert.throws(() => checkMapOnPhones(['const other=1;']), /no page with a map/);
});
