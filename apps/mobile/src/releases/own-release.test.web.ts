import { ownRelease } from './own-release';

afterEach(() => document.head.replaceChildren());

test('a page says which release it came with', () => {
  document.head.innerHTML = '<meta name="release" content="2026-12-22-0123456789ab">';
  expect(ownRelease()).toBe('2026-12-22-0123456789ab');
});

test.each(['', '<meta name="release" content="">'])(
  'a page that no release named does not guess: %j',
  (head) => {
    document.head.innerHTML = head;
    expect(ownRelease()).toBeUndefined();
  },
);
