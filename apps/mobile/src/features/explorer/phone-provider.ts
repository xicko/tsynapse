import { tsynapseNative } from 'tsynapse-native';

import { mostInPage, startsLargest, type Explorer } from './provider';
import { toldLikeTheHub } from './troubles';

async function told<Data>(answer: Promise<Data>): Promise<Data> {
  try {
    return await answer;
  } catch (error) {
    throw toldLikeTheHub(error);
  }
}

const { explorer: ofPhone } = tsynapseNative;

export const openAllFilesAccess = ofPhone?.openAllFilesAccess;

export const explorerOfPhone: Explorer | undefined = ofPhone
  ? {
      places: () => told(ofPhone.places()),
      list: ({ spot: { placeId, path }, sort, hidden, search }, cursor) => {
        const descending = startsLargest(sort);
        const request = { placeId, path, sort, descending, hidden, limit: mostInPage };
        const more = { ...(search ? { search } : {}), ...(cursor ? { cursor } : {}) };
        return told(ofPhone.list({ ...request, ...more }));
      },
      look: ({ placeId, path }) => told(ofPhone.look(placeId, path)),
      changes: undefined,
      thumbnail: ({ placeId, path }) => told(ofPhone.thumbnail(placeId, path)),
    }
  : undefined;
