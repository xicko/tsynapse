import { parseInline } from '../text/markdown/inline';

import { siteAt } from './site-address';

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
