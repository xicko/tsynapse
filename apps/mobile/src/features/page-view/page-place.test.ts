import { framedAddress, staysInPage } from './page-place';

test('the web view stays with its page', () => {
  const hub = 'http://hub.test:7420';
  const page = `${hub}/api/v1/agent-pages/one`;
  const stays = (target: string) => staysInPage(target, hub, '/agent-pages/one');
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

test('a file and an attachment have pages of their own', () => {
  const hub = 'http://hub.test:7420';
  expect(framedAddress(hub, '/files/one/page')).toBe(
    `${hub}/api/v1/files/one/page/view?replies=true`,
  );
  expect(staysInPage(`${hub}/api/v1/files/one/page/document`, hub, '/files/one/page')).toBe(true);
  expect(staysInPage(`${hub}/api/v1/files/one/content`, hub, '/files/one/page')).toBe(false);
  expect(staysInPage(`${hub}/api/v1/files/two/page/view`, hub, '/files/one/page')).toBe(false);
});
