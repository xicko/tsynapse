import type { Job } from '@tsynapse/api';

import { changesOf, checkDraft, draftOf, newDraft, type JobDraft } from './job-draft';

const job: Job = {
  id: 'job-1',
  name: 'Stand up',
  kind: 'reminder',
  schedule: '0 9 * * 1-5',
  timeZone: 'Europe/London',
  parameters: { message: 'Stretch' },
  enabled: true,
  createdAt: '2026-01-02T03:04:05Z',
  updatedAt: '2026-01-02T03:04:05Z',
};
const draft = (part: Partial<JobDraft>): JobDraft => ({ ...draftOf(job), ...part });
const problemsOf = (part: Partial<JobDraft>) => {
  const checked = checkDraft(draft(part));
  return 'problems' in checked ? Object.keys(checked.problems) : [];
};
const parametersOf = (part: Partial<JobDraft>) => {
  const checked = checkDraft(draft(part));
  return 'body' in checked ? checked.body.parameters : undefined;
};

test('a job that was opened and not changed has no changes', () => {
  const checked = checkDraft(draftOf(job));
  expect('body' in checked && changesOf(job, checked.body)).toEqual({});
});

test('only what changed is sent, and parameters go as a whole', () => {
  const dayCount: Job = {
    ...job,
    kind: 'day_count',
    parameters: { since: '2025-01-01', message: 'days' },
  };
  const checked = checkDraft({ ...draftOf(dayCount), name: ' Move ', since: '2025-02-01' });
  expect('body' in checked && changesOf(dayCount, checked.body)).toEqual({
    name: 'Move',
    parameters: { since: '2025-02-01', message: 'days' },
  });
});

test('each kind sends only its own parameters', () => {
  const filled = { message: ' text ', since: '2025/02/01', url: ' http://example.com ' };
  expect(parametersOf({ ...filled, kind: 'reminder' })).toEqual({ message: 'text' });
  expect(parametersOf({ ...filled, kind: 'health_check' })).toEqual({ url: 'http://example.com' });
  expect(parametersOf({ ...filled, kind: 'day_count' })).toEqual({
    since: '2025-02-01',
    message: 'text',
  });
  expect(parametersOf({ ...filled, kind: 'day_count', message: '' })).toEqual({
    since: '2025-02-01',
  });
});

test('all missing fields are named at once', () => {
  const checked = checkDraft({ ...newDraft(), timeZone: ' ' });
  expect('problems' in checked && Object.keys(checked.problems).sort()).toEqual([
    'name',
    'parameters.message',
    'timeZone',
  ]);
  expect(problemsOf({ name: '', schedule: { ...draftOf(job).schedule, time: 'x' } })).toEqual([
    'name',
    'time',
  ]);
  expect(problemsOf({ kind: 'health_check', url: ' ' })).toEqual(['parameters.url']);
});

test.each(['', '2025-02-30', '2025-13-01', '1 March', '25-01-01'])(
  'the date %j is refused',
  (since) => expect(problemsOf({ kind: 'day_count', since })).toEqual(['parameters.since']),
);
