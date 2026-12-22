export const jobKeys = {
  list: ['jobs', 'list'],
  detail: (jobId: string) => ['jobs', 'detail', jobId],
  runs: (jobId: string) => ['jobs', 'runs', jobId],
} as const;
