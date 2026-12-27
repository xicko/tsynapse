import { resolve } from 'node:path';
import { setTimeout as wait } from 'node:timers/promises';
import { TextDecoder, TextEncoder } from 'node:util';

import { JSDOM, VirtualConsole } from 'jsdom';

import { serveExport } from './serve-export.mjs';

const root = resolve(process.argv[2] ?? 'dist');
const patience = Number(process.argv[3] ?? 120_000);
const longestText = 600;
const mostErrors = 3;
const pages = [
  ['/devices', 'No devices yet'],
  ['/notifications', 'No notifications yet'],
  ['/agents', 'No agents yet'],
  ['/storage', 'No files yet'],
];
const broken = 'This screen stopped working';

class Observer {
  observe() {}
  unobserve() {}
  disconnect() {}
}

function complete(window) {
  const nothing = () => undefined;
  const drawing = new Proxy({}, { get: () => nothing });
  Object.assign(window, {
    AbortController,
    AbortSignal,
    BroadcastChannel,
    TextDecoder,
    TextEncoder,
    Headers,
    Request,
    Response,
    structuredClone,
    IntersectionObserver: Observer,
    ResizeObserver: Observer,
    fetch: (input, init) => fetch(new URL(input.url ?? input, window.location.href), init),
    matchMedia: (media) => ({
      media,
      matches: false,
      addEventListener: nothing,
      removeEventListener: nothing,
      addListener: nothing,
      removeListener: nothing,
    }),
    scrollTo: nothing,
  });
  window.HTMLCanvasElement.prototype.getContext = () => drawing;
}

async function open(address, wanted) {
  const errors = [];
  const virtualConsole = new VirtualConsole();
  virtualConsole.on('jsdomError', (error) => errors.push(error.detail?.stack ?? error.message));
  virtualConsole.on('error', (...parts) =>
    errors.push(parts.map((part) => part?.stack ?? part).join(' ')),
  );
  const { window } = await JSDOM.fromURL(address, {
    runScripts: 'dangerously',
    resources: 'usable',
    pretendToBeVisual: true,
    virtualConsole,
    beforeParse: complete,
  });
  const text = () => window.document.body?.textContent ?? '';
  for (let waited = 0; waited < patience; waited += 50) {
    if (text().includes(wanted) || text().includes(broken)) break;
    await wait(50);
  }
  const seen = text();
  window.close();
  return { seen, errors };
}

const { origin } = await serveExport(root);

async function check([path, wanted]) {
  const { seen, errors } = await open(`${origin}${path}`, wanted);
  if (seen.includes(wanted)) return true;
  console.error(`${path} does not start: it lacks "${wanted}" and says`);
  console.error(seen.trim().slice(0, longestText));
  for (const error of errors.slice(0, mostErrors)) console.error(error.slice(0, longestText));
  return false;
}

const started = await Promise.all(pages.map(check));
process.exit(started.every(Boolean) ? 0 : 1);
