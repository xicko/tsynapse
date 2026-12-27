import type { FileSearch } from '@tsynapse/api';

import { countOf, howItWasSearched } from './search-words';

const answer = (source: FileSearch['source'], complete: boolean, count = 1) => ({
  source,
  complete,
  items: Array.from({ length: count }),
});

test.each([
  [answer('spotlight', true), undefined, '1 found'],
  [answer('spotlight', false), 'It could not search everywhere.', '1+ found'],
  [answer('spotlight', false, 100), /best 100/, '100+ found'],
  [answer('windows_search', true), /that Windows indexes/, '1 found'],
  [answer('locate', false), /once a day.* It could not search everywhere\.$/, '1+ found'],
  [answer('walk', true, 0), 'Only the home folder was searched.', 'Nothing found'],
  [answer('walk', false, 0), 'Only a part of the home folder was searched.', 'Nothing found'],
])('%j says how it was searched', (given, said, count) => {
  const text = howItWasSearched(given);
  if (said === undefined) expect(text).toBeUndefined();
  else expect(text).toEqual(typeof said === 'string' ? said : expect.stringMatching(said));
  expect(countOf(given)).toBe(count);
});
