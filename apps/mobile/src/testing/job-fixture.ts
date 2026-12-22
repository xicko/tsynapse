import type { Job, JobRun } from '@tsynapse/api';

export function createJob(overrides: Partial<Job> = {}): Job {
  return {
    id: 'job-1',
    name: 'Stand up',
    kind: 'reminder',
    schedule: '0 9 * * 1-5',
    timeZone: 'Europe/London',
    parameters: { message: 'Stretch your legs' },
    enabled: true,
    createdAt: '2026-01-02T03:04:05Z',
    updatedAt: '2026-01-02T03:04:05Z',
    ...overrides,
  };
}

export function createRun(overrides: Partial<JobRun> = {}): JobRun {
  return {
    id: 'run-1',
    status: 'succeeded',
    trigger: 'schedule',
    startedAt: '2026-01-02T03:04:05Z',
    ...overrides,
  };
}
