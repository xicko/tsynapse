import type { Job } from '@tsynapse/api';

import { createJob } from '@/testing/job-fixture';

import { changesIn, checkLater, laterOf, newLater, type LaterDraft } from './later-draft';

const now = new Date('2026-01-05T15:00:00').getTime();
const draft = (part: Partial<LaterDraft>): LaterDraft => ({ ...newLater('go on', now), ...part });
const check = (part: Partial<LaterDraft>, reset?: Date) => checkLater(draft(part), now, reset);
const planOf = (part: Partial<LaterDraft>, reset?: Date) => {
  const checked = check(part, reset);
  if ('problems' in checked) throw new Error(JSON.stringify(checked.problems));
  return checked.plan;
};
const problemsOf = (part: Partial<LaterDraft>) => {
  const checked = check(part);
  return 'problems' in checked ? Object.keys(checked.problems) : [];
};
const nightly = (part: Partial<Job> = {}): Job =>
  createJob({
    kind: 'agent_prompt',
    schedule: '30 23 * * *',
    timeZone: newLater('', now).timeZone,
    parameters: { agent: { text: 'go on', sessionId: 's-1', whenAway: 'wait', waitHours: 12 } },
    ...part,
  });

test('a new prompt goes out tonight and waits half a day for its computer', () => {
  expect(planOf({})).toMatchObject({
    times: { runAt: new Date('2026-01-05T23:30:00').toISOString() },
    whenAway: 'wait',
    waitHours: 12,
  });
  expect(planOf({ whenOff: 'skip' })).toMatchObject({ whenAway: 'skip' });
});

test('a new prompt wakes its computer, and one that exists goes on as it was', () => {
  const existing = nightly();
  const waking = nightly({ parameters: { agent: { text: 'go on', nodeId: 'desk', wake: true } } });
  expect(planOf({}).wake).toBe(true);
  expect([laterOf(existing, now).wakes, laterOf(waking, now).wakes]).toEqual([false, true]);
  const changeOf = (job: Job, wakes: boolean) => {
    const checked = checkLater({ ...laterOf(job, now), wakes }, now, undefined);
    return 'plan' in checked && changesIn(job, checked.plan).parameters?.agent;
  };
  expect(changeOf(existing, true)).toMatchObject({ text: 'go on', sessionId: 's-1', wake: true });
  expect(changeOf(waking, false)).not.toHaveProperty('wake');
});

test('a picked time and the reset of a limit become one time', () => {
  expect(planOf({ moment: 'pick', day: '2026-01-07', clock: '07:15' }).times).toEqual({
    runAt: new Date('2026-01-07T07:15:00').toISOString(),
  });
  const reset = new Date('2026-01-05T18:01:00');
  expect(planOf({ moment: 'reset' }, reset).times).toEqual({ runAt: reset.toISOString() });
});

test('a repeated prompt can end on a day or after some times', () => {
  const repeat = { moment: 'repeat' } as const;
  expect(planOf(repeat).times).toEqual({ schedule: '30 23 * * *', limits: {} });
  expect(planOf({ ...repeat, ending: 'runs', runs: '3' }).times).toMatchObject({
    limits: { mostRuns: 3 },
  });
  expect(planOf({ ...repeat, ending: 'date', endsOn: '2026-01-09' }).times).toMatchObject({
    limits: { endsAt: new Date('2026-01-09T23:59:59').toISOString() },
  });
});

test('says what is missing', () => {
  expect(problemsOf({ text: ' ' })).toEqual(['text']);
  expect(problemsOf({ moment: 'pick', clock: '' })).toEqual(['clock']);
  expect(problemsOf({ moment: 'pick', day: '', clock: '23:00' })).toEqual(['clock']);
  expect(problemsOf({ moment: 'pick', clock: '14:00' })).toEqual(['clock']);
  expect(problemsOf({ moment: 'reset' })).toEqual(['clock']);
  expect(problemsOf({ moment: 'repeat', ending: 'runs', runs: '0' })).toEqual(['runs']);
  expect(problemsOf({ moment: 'repeat', ending: 'date', endsOn: '2026-01-01' })).toEqual([
    'endsOn',
  ]);
});

test('a plan that was opened and not changed has no changes', () => {
  const limits = { endsAt: new Date('2026-02-01T23:59:59').toISOString() };
  const runAt = new Date('2026-01-06T07:00:00').toISOString();
  for (const job of [
    nightly(),
    nightly({ limits: { mostRuns: 4 } }),
    nightly({ limits }),
    nightly({ schedule: '', runAt }),
  ]) {
    const checked = checkLater(laterOf(job, now), now, undefined);
    expect('plan' in checked && changesIn(job, checked.plan)).toEqual({});
  }
});

test('only what changed is sent, and a plan that is over goes on', () => {
  const changed = checkLater({ ...laterOf(nightly(), now), text: 'stop' }, now, undefined);
  expect('plan' in changed && changesIn(nightly(), changed.plan)).toEqual({
    parameters: { agent: { text: 'stop', sessionId: 's-1', whenAway: 'wait', waitHours: 12 } },
  });
  const over = nightly({ over: 'runs', enabled: false, limits: { mostRuns: 4 } });
  const again = checkLater({ ...laterOf(over, now), runs: '8' }, now, undefined);
  expect('plan' in again && changesIn(over, again.plan)).toEqual({
    schedule: '30 23 * * *',
    limits: { mostRuns: 8 },
    enabled: true,
  });
});
