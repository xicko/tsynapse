import { readdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';

const root = resolve(process.argv[2] ?? 'dist');
const scripts = '_expo/static/js/web';
const drawings = 'assets/assets/characters';
const quietCat = /^chinchilla-cat\..+\.png$/;
const page = join(root, 'index.html');

const html = readFileSync(page, 'utf8');
const linksTo = (folder, pattern, kind) =>
  readdirSync(join(root, folder))
    .filter((name) => pattern.test(name))
    .map((name) => `/${folder}/${name}`)
    .filter((address) => !html.includes(address))
    .sort()
    .map((address) => `<link rel="prefetch" as="${kind}" href="${address}">`);

const cat = linksTo(drawings, quietCat, 'image');
if (cat.length !== 1) throw new Error(`${drawings} has ${cat.length} drawings of the quiet cat`);
const links = [...linksTo(scripts, /\.js$/, 'script'), ...cat];

if (!html.includes('</head>')) throw new Error('index.html has no head');
writeFileSync(
  page,
  html.replace('</head>', () => `${links.join('\n')}\n</head>`),
);
