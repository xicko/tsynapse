import { idOf } from '../testing/fake-agents';

import { attachedIn, attachedPage } from './attached-page';

test('an attached page is found again in its address', () => {
  expect(attachedIn(attachedPage(idOf(1)))).toBe(idOf(1));
});

test.each(['attached-', 'attached-1', 'attached-../../settings', `attached-${idOf(1)}/x`, idOf(1)])(
  '%s names no attachment',
  (pageId) => expect(attachedIn(pageId)).toBeUndefined(),
);
