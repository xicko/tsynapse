import { readFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { gzipSync } from 'node:zlib';

const root = resolve(process.argv[2] ?? 'dist');
const mostCompressed = 1_100_000;
const mostScripts = 12;
const loadedAtTheStart = /<(?:script[^>]+src|link rel="preload"[^>]+href)="(\/_expo\/[^"]+\.js)"/g;
const inKilobytes = (bytes) => `${(bytes / 1000).toFixed(1)} kB`;

const scripts = Array.from(
  readFileSync(join(root, 'index.html'), 'utf8').matchAll(loadedAtTheStart),
  ([, address]) => readFileSync(join(root, address)),
);
const sum = (sizes) => sizes.reduce((all, size) => all + size, 0);
const plain = sum(scripts.map(({ length }) => length));
const compressed = sum(scripts.map((script) => gzipSync(script).length));

console.log(
  `The start loads ${scripts.length} scripts, ${inKilobytes(plain)}, ${inKilobytes(compressed)} compressed`,
);
if (compressed > mostCompressed || scripts.length > mostScripts) {
  console.error(
    `The start may load ${mostScripts} scripts and ${inKilobytes(mostCompressed)} compressed. Load what the first page does not show with import().`,
  );
  process.exitCode = 1;
}
