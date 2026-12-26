import { parseInline } from '../text/markdown/inline';

import { namesAnother, siteAt } from './site-address';

test.each([
  ['http://localhost:5173', { port: 5173, path: '/' }],
  ['http://127.0.0.1:8080/a?b=1#c', { port: 8080, path: '/a?b=1#c' }],
  ['http://[::1]:3000/cart', { port: 3000, path: '/cart' }],
  ['HTTP://0.0.0.0/', { port: 80, path: '/' }],
])('%s is a page on the computer of the agent', (address, site) =>
  expect(siteAt(address)).toEqual(site),
);

test.each([
  'https://localhost:5173',
  'http://localhost.example.com:5173',
  'http://localhost:5173@example.com/',
  'http://localhost:99999/',
  'http://example.com/?http://localhost:5173',
  'http://100.64.0.7:5173/',
  'javascript:alert(1)',
])('%s is no page on the computer of the agent', (address) =>
  expect(siteAt(address)).toBeUndefined(),
);

test('an address in code is a link only when it leads to such a page', () => {
  const target = 'http://localhost:5173/';
  expect(parseInline(`Open \`${target}\``)).toContainEqual({
    kind: 'link',
    target,
    spans: [{ kind: 'code', text: target }],
  });
  expect(JSON.stringify(parseInline('`https://example.com/`'))).not.toContain('"link"');
});

describe('a link to port 5173 whose text is', () => {
  const site = { port: 5173, path: '/cart' };
  test.each([
    'the basket',
    'http://localhost:5173/',
    'localhost:5173',
    '127.0.0.1:5173/cart',
    'http://[::1]:5173',
    'Version 1.2 of the shop',
  ])('%s opens at once', (text) => expect(namesAnother(text, site)).toBe(false));

  test.each([
    'https://bank.example',
    'bank.example',
    'Log in at www.bank.example.',
    'bank\u3002example',
    'http://localhost:3000/',
    'localhost',
    'https://localhost:5173',
    'localhost:5173.bank.example',
    '192.0.2.7:5173',
    'http://[2001:db8::7]:5173/',
    'a.'.repeat(400),
    'http://localhost:5173 or bank.example',
  ])('%s asks first', (text) => expect(namesAnother(text, site)).toBe(true));
});
