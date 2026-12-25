import { readdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join, resolve } from 'node:path';

const root = resolve(process.argv[2] ?? 'dist');
const scripts = '_expo/static/js/web';
const page = join(root, 'index.html');

const html = readFileSync(page, 'utf8');
const links = readdirSync(join(root, scripts))
  .filter((name) => name.endsWith('.js'))
  .map((name) => `/${scripts}/${name}`)
  .filter((address) => !html.includes(address))
  .sort()
  .map((address) => `<link rel="prefetch" as="script" href="${address}">`);

if (!html.includes('</head>')) throw new Error('index.html has no head');
writeFileSync(
  page,
  html.replace('</head>', () => `${links.join('\n')}\n</head>`),
);
