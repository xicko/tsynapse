import { createReadStream, existsSync, statSync } from 'node:fs';
import { createServer } from 'node:http';
import { extname, join, resolve } from 'node:path';
import { setTimeout as wait } from 'node:timers/promises';
import { TextDecoder, TextEncoder } from 'node:util';

import { JSDOM, VirtualConsole } from 'jsdom';

const root = resolve(process.argv[2] ?? 'dist');
const patience = Number(process.argv[3] ?? 20_000);
const longestText = 600;
const mostErrors = 3;
const types = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css' };
const pages = [
  ['/devices', 'No devices yet'],
  ['/notifications', 'No notifications yet'],
  ['/agents', 'No agents yet'],
  ['/storage', 'No files yet'],
];
const broken = 'This screen stopped working';

function answer({ url }, response) {
  const { pathname } = new URL(url, 'http://hub.test');
  if (pathname.startsWith('/api/')) {
    response.setHeader('Content-Type', 'application/json');
    response.end(JSON.stringify({ items: [], kinds: [], alertsEnabled: true, wakeEnabled: true }));
    return;
  }
  const asked = join(root, pathname);
  const file = existsSync(asked) && statSync(asked).isFile() ? asked : join(root, 'index.html');
  response.setHeader('Content-Type', types[extname(file)] ?? 'application/octet-stream');
  createReadStream(file).pipe(response);
}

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

const server = createServer(answer);
await new Promise((ready) => server.listen(0, '127.0.0.1', ready));
const origin = `http://127.0.0.1:${server.address().port}`;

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
