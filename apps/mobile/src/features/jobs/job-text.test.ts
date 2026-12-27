import { createRun } from '@/testing/job-fixture';

import { runLength } from './job-text';

const startedAt = '2026-01-02T09:00:00Z';

test.each([
  ['2026-01-02T09:00:00.400Z', '400 ms'],
  ['2026-01-02T09:00:12.300Z', '12.3 s'],
  ['2026-01-02T09:01:00Z', '1 min'],
  ['2026-01-02T11:10:00Z', '2 h'],
])('a run that ends at %s took %s', (finishedAt, words) => {
  expect(runLength(createRun({ startedAt, finishedAt }))).toBe(words);
});
