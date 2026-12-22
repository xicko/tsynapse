export const jobKeys = {
  all: ['jobs'],
  list: ['jobs', 'list'],
  detail: (jobId: string) => ['jobs', 'detail', jobId],
  runs: (jobId: string) => ['jobs', 'runs', jobId],
  enable: (jobId: string) => ['jobs', 'enable', jobId],
  remove: (jobId: string) => ['jobs', 'remove', jobId],
  start: (jobId: string) => ['jobs', 'start', jobId],
} as const;
