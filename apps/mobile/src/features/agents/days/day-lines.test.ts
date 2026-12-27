import type { AgentTokenDays } from '@tsynapse/api';

import { linesOfLimits, linesOfProjects } from './day-lines';

const days = ['2026-01-01T00:00:00Z', '2026-01-02T00:00:00Z', '2026-01-03T00:00:00Z'] as const;

const use = (day: string, projectId: string | undefined, output: number) => ({
  day,
  ...(projectId ? { projectId } : {}),
  tokens: { input: 0, cacheWrite: 0, cacheRead: 1_000, output },
});

const valuesOf = (lines: ReturnType<typeof linesOfProjects>) =>
  lines.map(({ name, points }) => [name, ...points.map(({ value }) => value)]);

const projects = ['a', 'b', 'c', 'd', 'e'].map((id) => ({ id, name: `Project ${id}` }));

test('the first line has everything, also what belongs to no project, then the four largest follow', () => {
  const known: AgentTokenDays = {
    days,
    items: [
      ...projects.map(({ id }, index) => use(days[0], id, index + 1)),
      use(days[2], 'b', 40),
      use(days[2], undefined, 7),
      use(days[2], 'gone', 3),
    ],
  };
  expect(valuesOf(linesOfProjects(known, projects))).toEqual([
    ['All agents', 15, 0, 50],
    ['Project b', 2, 0, 40],
    ['Project e', 5, 0, 0],
    ['Project d', 4, 0, 0],
    ['Project c', 3, 0, 0],
  ]);
});

test('one project alone is one line', () => {
  const known = { days, items: [use(days[1], 'a', 5)] };
  expect(valuesOf(linesOfProjects(known, projects))).toEqual([['All agents', 0, 5, 0]]);
});

test('a limit begins with the first day that was read, and a limit of hours is left out', () => {
  const read = (accountId: string, name: string, day: string, points: number) => ({
    accountId,
    name,
    day,
    points,
  });
  const known = {
    days,
    items: [
      read('one', '7 days', days[1], 12),
      read('one', '5 hours', days[1], 90),
      read('other', '7 days', days[0], 50),
    ],
  };
  const limits = [
    { name: '5 hours', windowMinutes: 300 },
    { name: '7 days', windowMinutes: 10_080 },
  ];
  expect(valuesOf(linesOfLimits(known, 'one', limits))).toEqual([['7 days', 12, 0]]);
});
