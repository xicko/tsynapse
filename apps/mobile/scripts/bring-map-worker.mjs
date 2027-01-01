import { copyFileSync, readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { join, resolve } from 'node:path';

const root = resolve(process.argv[2] ?? 'dist');
const from = createRequire(import.meta.url);
const folder = join(from.resolve('maplibre-gl/package.json'), '..');
const { version } = JSON.parse(readFileSync(join(folder, 'package.json'), 'utf8'));

copyFileSync(
  join(folder, 'dist/maplibre-gl-csp-worker.js'),
  join(root, `_expo/static/map-worker-${version}.js`),
);
