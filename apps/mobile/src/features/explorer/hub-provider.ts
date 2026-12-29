import type { Api } from '@tsynapse/api';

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
  thumbnail: undefined,
});
