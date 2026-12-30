import { parseArgs } from 'node:util';

import { sizes } from '../all-pages/open-page.mjs';
import { pages } from '../all-pages/pages.mjs';
import { empty, failed, good, never, refused, unreachable } from '../all-pages/rules.mjs';

const states = { usual: good, empty, loading: never, failed, refused, unreachable };
const languages = { en: 'en', mn: 'mn' };
const options = {
  size: { type: 'string', default: 'phone,window' },
  theme: { type: 'string', default: 'light,dark' },
  data: { type: 'string', default: 'usual' },
  language: { type: 'string', default: 'en' },
  press: { type: 'string', multiple: true },
  type: { type: 'string', multiple: true },
  menu: { type: 'string', multiple: true },
};

function choose(kind, wanted, known, read = (name) => known[name]) {
  return wanted.split(',').map((name) => {
    const value = read(name);
    if (value) return { name, value };
    throw new Error(`there is no ${kind} "${name}", only ${Object.keys(known).join(', ')}`);
  });
}

function sizeOf(name) {
  const [, width, height] = /^(\d+)x(\d+)$/.exec(name) ?? [];
  return width ? { width: Number(width), height: Number(height) } : sizes[name];
}

const asName = (text) => text.replace(/\W+/g, '-').replace(/^-|-$/g, '').toLowerCase();

function findPage(wanted) {
  const known = pages.find(({ name, path }) => name === wanted || path === wanted);
  if (known) return known;
  if (!wanted.startsWith('/')) {
    throw new Error(`there is no page "${wanted}". "pnpm look" names all of them`);
  }
  return { name: asName(wanted) || 'start', path: wanted };
}

export const listPages = () => {
  const widest = Math.max(...pages.map(({ name }) => name.length));
  return pages.map(({ name, path }) => `${name.padEnd(widest)}  ${path}`).join('\n');
};

export function readWishes(args) {
  const { values, positionals, tokens } = parseArgs({
    args,
    options,
    allowPositionals: true,
    tokens: true,
  });
  if (positionals.length === 0) return undefined;
  if (positionals.length > 1) throw new Error('name one page, and what to press in quotes');
  const page = findPage(positionals[0]);
  const steps = tokens
    .filter(({ kind, name }) => kind === 'option' && ['press', 'type', 'menu'].includes(name))
    .map(({ name, value }) => ({ does: name, text: value }));
  const pressed = steps.filter(({ does }) => does !== 'type').map(({ text }) => asName(text));
  const name = [page.name, ...pressed].join('-');
  const views = choose('size', values.size, sizes, sizeOf).flatMap((size) =>
    choose('theme', values.theme, { light: 'light', dark: 'dark' }).flatMap((theme) =>
      choose('data', values.data, states).flatMap((data) =>
        choose('language', values.language, languages).map((language) => ({
          name: [
            size.name,
            theme.name,
            data.name,
            ...(language.name === 'en' ? [] : [language.name]),
          ].join('-'),
          size: size.value,
          theme: theme.value,
          rule: data.value,
          language: language.value,
          hasItsWords: data.name === 'usual' && language.name === 'en',
          mayFail: ['failed', 'refused', 'unreachable'].includes(data.name),
        })),
      ),
    ),
  );
  return { page: { ...page, name }, steps, views };
}
