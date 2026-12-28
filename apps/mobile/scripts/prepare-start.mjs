import { readdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';

const root = resolve(process.argv[2] ?? 'dist');
const scripts = '_expo/static/js/web';
const drawings = 'assets/assets/characters';
const quietCat = /^chinchilla-cat\..+\.png$/;
const ofTheStart = /\/(app|drawing|moving|routing)-[0-9a-f]{32}\.js$/;
const loadedByThePage = /<script[^>]+src="(\/_expo\/[^"]+\.js)"/g;
const lazyParts = /"paths":(\{(?:"\d+":(?:\[(?:"[^"]*",?)*\]|"[^"]*"),?)*\})/g;
const page = join(root, 'index.html');

const read = (address) => readFileSync(join(root, address), 'utf8');
const groupsIn = (address) =>
  Array.from(read(address).matchAll(lazyParts), ([, paths]) =>
    Object.values(JSON.parse(paths)).map((group) => [group].flat()),
  ).flat();

const html = readFileSync(page, 'utf8');
const inPage = Array.from(html.matchAll(loadedByThePage), ([, address]) => address);
if (inPage.length === 0) throw new Error('index.html loads no script');

const first = new Set(
  inPage
    .flatMap(groupsIn)
    .filter((group) => group.some((address) => ofTheStart.test(address)))
    .flat(),
);
if (first.size === 0) throw new Error('the entry names no script of the start');

const all = readdirSync(join(root, scripts))
  .filter((name) => name.endsWith('.js'))
  .map((name) => `/${scripts}/${name}`);
const uses = new Map(all.map((address) => [address, 0]));
for (const needed of all.flatMap(groupsIn).flat()) uses.set(needed, uses.get(needed) + 1);
const cat = readdirSync(join(root, drawings)).filter((name) => quietCat.test(name));
if (cat.length !== 1) throw new Error(`${drawings} has ${cat.length} drawings of the quiet cat`);
const later = all
  .filter((address) => !inPage.includes(address) && !first.has(address))
  .sort((one, other) => uses.get(other) - uses.get(one) || (one < other ? -1 : 1));

const links = Array.from(first, (address) => `<link rel="preload" as="script" href="${address}">`);
const screens = JSON.stringify([...later, `/${drawings}/${cat[0]}`]);
const firstScript = html.search(/<script[^>]+src="\/_expo\//);
writeFileSync(
  page,
  [
    html.slice(0, firstScript),
    ...links.map((link) => `${link}\n`),
    `<script type="application/json" id="screens">${screens}</script>\n`,
    html.slice(firstScript),
  ].join(''),
);
