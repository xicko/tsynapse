import type { NewPhoneJob, PhoneExplorer, PhoneJob } from 'tsynapse-native';

export const fileJobs = {
  all: [] as readonly PhoneJob[],
  listeners: new Set<(jobId: string) => void>(),
  calls: [] as string[],
  wishes: [] as readonly NewPhoneJob[],
};

export function resetFileJobs() {
  fileJobs.all = [];
  fileJobs.listeners.clear();
  fileJobs.calls = [];
  fileJobs.wishes = [];
}

const jobOf = ({ kind, items = [] }: NewPhoneJob): PhoneJob => ({
  id: `job ${fileJobs.all.length + 1}`,
  kind,
  state: 'running',
  names: items.map(({ path }) => path.slice(path.lastIndexOf('/') + 1)).slice(0, 3),
  itemCount: items.length,
  doneFiles: 0,
  doneBytes: 0,
  problems: [],
  problemCount: 0,
  canUndo: false,
  startedAt: '2026-01-01T00:00:00Z',
});

const tellJob = (call: string) => {
  fileJobs.calls.push(call);
  return Promise.resolve();
};

type Reading = 'places' | 'list' | 'look' | 'addressOf' | 'thumbnail' | 'openAllFilesAccess';

export const changesOfFiles: Omit<PhoneExplorer, Reading> = {
  makeFolder: (_placeId, _path, name) => Promise.resolve({ name, kind: 'folder' }),
  rename: (_placeId, _path, name) => Promise.resolve({ name, kind: 'file' }),
  start: (job) => {
    fileJobs.calls.push(job.kind);
    fileJobs.wishes = [...fileJobs.wishes, job];
    const started = jobOf(job);
    fileJobs.all = [started, ...fileJobs.all];
    return Promise.resolve(started);
  },
  jobs: () => Promise.resolve(fileJobs.all),
  answer: (jobId, whenThere) => tellJob(`answer ${jobId} ${whenThere}`),
  undo: (jobId) => {
    const job = fileJobs.all.find(({ id }) => id === jobId);
    if (!job) return Promise.reject(new Error('missing'));
    fileJobs.calls.push(`undo ${jobId}`);
    return Promise.resolve({ ...job, id: `${jobId} back`, canUndo: false });
  },
  stop: (jobId) => tellJob(`stop ${jobId}`),
  onJobChanged: (listener) => {
    fileJobs.listeners.add(listener);
    return () => fileJobs.listeners.delete(listener);
  },
};
