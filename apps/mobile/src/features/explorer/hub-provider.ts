import type { Api } from '@tsynapse/api';

import { newId } from '@/features/files/transfers/transfer';
import { unwrap } from '@/hub/unwrap';

import { mostInPage, startsLargest, type Explorer } from './provider';

export const explorerOfHub = (api: Api): Explorer => ({
  places: async (deviceId, signal) => {
    const query = { deviceId };
    return (await unwrap(api.GET('/explorer/places', { params: { query }, signal }))).items;
  },
  list: ({ spot, sort, hidden, search }, cursor, signal) => {
    const descending = startsLargest(sort);
    const query = { ...spot, sort, descending, hidden, limit: mostInPage, cursor };
    const found = search ? { search } : {};
    return unwrap(
      api.GET('/explorer/entries', { params: { query: { ...query, ...found } }, signal }),
    );
  },
  look: (spot, signal) =>
    unwrap(api.GET('/explorer/entry', { params: { query: { ...spot } }, signal })),
  changes: {
    makeFolder: (at, name) => unwrap(api.POST('/explorer/folders', { body: { at, name } })),
    rename: (at, name) => unwrap(api.POST('/explorer/renames', { body: { at, name } })),
    start: (job) => {
      const header = { 'Idempotency-Key': newId('request') };
      return unwrap(
        api.POST('/explorer/jobs', { params: { header }, body: { whenThere: 'ask', ...job } }),
      );
    },
    jobs: async (deviceId, signal) => {
      const query = { deviceId };
      return (await unwrap(api.GET('/explorer/jobs', { params: { query }, signal }))).items;
    },
    answer: (deviceId, jobId, body) => {
      const params = { query: { deviceId }, path: { jobId } };
      return api.POST('/explorer/jobs/{jobId}/answers', { params, body });
    },
    stop: (deviceId, jobId) => {
      const params = { query: { deviceId }, path: { jobId } };
      return api.DELETE('/explorer/jobs/{jobId}', { params });
    },
    undo: (deviceId, jobId) => {
      const params = { query: { deviceId }, path: { jobId } };
      return unwrap(api.POST('/explorer/jobs/{jobId}/undo', { params }));
    },
  },
  thumbnail: undefined,
});
