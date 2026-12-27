export const jobKeys = {
  all: ['jobs'],
  list: ['jobs', 'list'],
  detail: (jobId: string) => ['jobs', 'detail', jobId],
  runs: (jobId: string) => ['jobs', 'runs', jobId],
  output: (jobId: string, runId: string, isRunning: boolean) => [
    'jobs',
    'output',
    jobId,
    runId,
    isRunning,
  ],
  projects: (nodeId: string) => ['jobs', 'projects', nodeId],
  stop: (runId: string) => ['jobs', 'stop', runId],
  allow: (jobId: string) => ['jobs', 'allow', jobId],
  enable: ['jobs', 'enable'],
  remove: (jobId: string) => ['jobs', 'remove', jobId],
  start: (jobId: string) => ['jobs', 'start', jobId],
} as const;
