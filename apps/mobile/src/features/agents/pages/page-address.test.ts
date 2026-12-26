import { growthOf, surelyNotLinear } from '@/testing/growth-of';

import { parseInline, type Span } from '../text/markdown/inline';

import { mayBecomeAPage, staysInPage } from './page-address';

function shown(spans: readonly Span[]): string {
  return spans
    .map((span) => {
      if (span.kind === 'page') return `[${shown(span.spans)}→${span.address}]`;
      return 'spans' in span ? shown(span.spans) : span.text;
    })
    .join('');
}

const read = (text: string) => shown(parseInline(text));

test.each([
  ['[Plan](file:///home/me/plan.html)', '[Plan→file:///home/me/plan.html]'],
  ['[Plan](<file:///home/me/my plan.html>)', '[Plan→file:///home/me/my plan.html]'],
  ['[Plan](docs/plan.htm#costs)', '[Plan→docs/plan.htm#costs]'],
  ['[Plan](C:\\work\\plan.html)', '[Plan→C:\\work\\plan.html]'],
  ['<file:///home/me/plan.html>', '[file:///home/me/plan.html→file:///home/me/plan.html]'],
  ['See file:///home/me/plan.html.', 'See [file:///home/me/plan.html→file:///home/me/plan.html].'],
  ['(~/pages/plan.html)', '([~/pages/plan.html→~/pages/plan.html])'],
  ['It is **/tmp/a/plan.html**', 'It is [/tmp/a/plan.html→/tmp/a/plan.html]'],
  ['`out/plan.html`', '[out/plan.html→out/plan.html]'],
])('%s opens a page', (text, expected) => expect(read(text)).toBe(expected));

test.each([
  'https://example.com/plan.html',
  '`plan.html`',
  '`src/**/*.html`',
  '`/home/me/plan.html.bak`',
  'and/or /home/me/plan.txt',
  'src/pages/plan.html',
  '/home/me/plan.html/../secret',
  '//example.com/plan.html',
])('%s opens no page of the computer', (text) =>
  expect(JSON.stringify(parseInline(text))).not.toContain('"page"'),
);

test('a link with another scheme is never a page', () => {
  expect(read('[a](javascript:x.html) [b](ftp://host/x.html)')).not.toContain('→');
});

test('a long text with many paths is read in linear time', () => {
  const growth = growthOf(2_000, (size) => parseInline('/a file:///b ~/c '.repeat(size)));
  expect(growth).toBeLessThan(surelyNotLinear);
});

test('an address that is still being written is held back', () => {
  expect(['f', 'file:/', 'file:///home/me'].every(mayBecomeAPage)).toBe(true);
  expect(mayBecomeAPage('fine')).toBe(false);
});

test('the web view stays with its page', () => {
  const hub = 'http://hub.test:7420';
  const page = `${hub}/api/v1/agent-pages/one`;
  const stays = (target: string) => staysInPage(target, hub, 'one');
  expect(
    [`${page}/view?replies=true`, `${page}/document?replies=true#a`, 'about:srcdoc'].every(stays),
  ).toBe(true);
  expect(
    [
      hub,
      `${page}/viewer`,
      `${hub}/api/v1/agent-pages/two/view`,
      `${page}/view/../../two/view`,
      'http://hub.test:7420.example.com/api/v1/agent-pages/one/view',
      'javascript:alert(1)',
      'tel:123',
    ].some(stays),
  ).toBe(false);
});
