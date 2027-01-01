import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';

import { parse } from 'acorn';
import { simple } from 'acorn-walk';

const from = createRequire(import.meta.url);

export const workerPath = from.resolve('maplibre-gl/dist/maplibre-gl-csp-worker.js');
export const workerText = readFileSync(workerPath, 'utf8');

function carriesWorker(script) {
  let isCarried = false;
  const look = (text) => {
    isCarried ||= text === workerText;
  };
  simple(parse(script, { ecmaVersion: 'latest' }), {
    Literal: ({ value }) => look(value),
    TemplateElement: ({ value }) => look(value.cooked),
  });
  return isCarried;
}

export function checkMapOnPhones(scripts) {
  const maps = scripts.filter((script) => script.includes('maplibregl-canvas'));
  if (maps.length === 0) throw new Error('the app for phones has no page with a map');
  if (!maps.every(carriesWorker)) {
    throw new Error('the map would not start on a phone: its page lacks the unchanged worker');
  }
}
