import { feedItems, joinNewest, olderCursor, type Feed } from './feed-pages';

type Item = { readonly id: string };
const page = (ids: string, nextCursor?: string) => ({
  items: Array.from(ids, (id) => ({ id })),
  ...(nextCursor ? { nextCursor } : {}),
});
const feed = (...pages: Feed<Item>['pages']): Feed<Item> => ({ pages });
const idsOf = (joined: Feed<Item> | undefined) =>
  joined &&
  feedItems(joined)
    .map(({ id }) => id)
    .join('');

const known = feed(page('hgf', 'f'), page('edc', 'c'));

test('puts new items before the ones already read and keeps the older cursor', () => {
  const joined = joinNewest([page('jih', 'h')], known);
  expect(idsOf(joined)).toBe('jihgfedc');
  expect(olderCursor(joined)).toBe('c');
});

test('drops an item that the newest page no longer has', () => {
  expect(idsOf(joinNewest([page('hfe', 'e')], known))).toBe('hfedc');
});

test('reports a gap when the newest page does not reach the known items', () => {
  expect(joinNewest([page('zyx', 'x')], known)).toBeUndefined();
  expect(idsOf(joinNewest([page('zyx', 'x'), page('wih', 'h')], known))).toBe('zyxwihgfedc');
});

test('believes the hub when its newest page is also its last', () => {
  const joined = joinNewest([page('h')], known);
  expect(idsOf(joined)).toBe('h');
  expect(olderCursor(joined)).toBeUndefined();
  expect(idsOf(joinNewest([page('')], known))).toBe('');
});

test('keeps the cursor of the newest page when nothing older is known', () => {
  const joined = joinNewest([page('hgf', 'f')], feed(page('hg', 'g')));
  expect(olderCursor(joined)).toBe('f');
});

test('takes the newest page when nothing was known', () => {
  expect(idsOf(joinNewest([page('ba', 'a')], feed(page(''))))).toBe('ba');
});
