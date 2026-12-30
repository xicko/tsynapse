import { t } from '@lingui/core/macro';
import type { Api } from '@tsynapse/api';

import { newId } from '@/features/files/transfers/transfer';
import { unwrap } from '@/hub/unwrap';

import { downloadAddress, thumbnailAddress, viewAddress } from './addresses';
import { mostInPage, startsLargest, type Explorer } from './provider';

export const explorerOfHub = (api: Api, hubAddress: string): Explorer => ({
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
    start: async ({ kind, ...job }) => {
      if (kind === 'restore') throw new Error(t`This computer cannot do that.`);
      const header = { 'Idempotency-Key': newId('request') };
      return unwrap(
        api.POST('/explorer/jobs', {
          params: { header },
          body: { whenThere: 'ask', kind, ...job },
        }),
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
    retry: (deviceId, jobId) => {
      const params = { query: { deviceId }, path: { jobId } };
      return unwrap(api.POST('/explorer/jobs/{jobId}/retry', { params }));
    },
  },
  expectFiles: (to, keys) => api.POST('/explorer/expected-files', { body: { to, keys } }),
  servers: {
    check: (deviceId, placeId, wish) => {
      const known = placeId === undefined ? {} : { placeId };
      return unwrap(api.POST('/explorer/server-checks', { body: { deviceId, ...known, ...wish } }));
    },
    add: (deviceId, wish) => unwrap(api.POST('/explorer/servers', { body: { deviceId, ...wish } })),
    change: (deviceId, placeId, body) => {
      const params = { query: { deviceId }, path: { placeId } };
      return unwrap(api.PATCH('/explorer/servers/{placeId}', { params, body }));
    },
    remove: (deviceId, placeId) => {
      const params = { query: { deviceId }, path: { placeId } };
      return api.DELETE('/explorer/servers/{placeId}', { params });
    },
  },
  content: {
    address: (spot) => Promise.resolve(viewAddress(hubAddress, spot)),
    download: (spot) => downloadAddress(hubAddress, spot),
    readPart: async (spot, { begin, end }, signal) => {
      const header = { Range: `bytes=${begin}-${end - 1}` };
      const params = { query: { ...spot, view: true }, header };
      const request = { params, parseAs: 'arrayBuffer', signal } as const;
      return (await api.GET('/explorer/content', request)).data;
    },
  },
  thumbnail: (spot, changedAt) => Promise.resolve(thumbnailAddress(hubAddress, spot, changedAt)),
});
