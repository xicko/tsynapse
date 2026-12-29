import { tsynapseNative, type PhoneExplorer } from 'tsynapse-native';

import { readPartHere } from '@/features/files/on-device/read-part-here';

import { mostInPage, startsLargest, type Explorer } from './provider';
import type { Spot } from './spot';
import { toldLikeTheHub } from './troubles';

async function told<Data>(answer: Promise<Data>): Promise<Data> {
  try {
    return await answer;
  } catch (error) {
    throw toldLikeTheHub(error);
  }
}

function explorerOf(phone: PhoneExplorer): Explorer {
  const address = ({ placeId, path }: Spot) => told(phone.addressOf(placeId, path));
  return {
    places: () => told(phone.places()),
    list: ({ spot: { placeId, path }, sort, hidden, search }, cursor) => {
      const descending = startsLargest(sort);
      const request = { placeId, path, sort, descending, hidden, limit: mostInPage };
      const more = { ...(search ? { search } : {}), ...(cursor ? { cursor } : {}) };
      return told(phone.list({ ...request, ...more }));
    },
    look: ({ placeId, path }) => told(phone.look(placeId, path)),
    changes: undefined,
    content: {
      address,
      download: undefined,
      readPart: async (spot, { begin, end }) => readPartHere(await address(spot), begin, end),
    },
    thumbnail: ({ placeId, path }) => told(phone.thumbnail(placeId, path)),
  };
}

const { explorer: ofPhone } = tsynapseNative;

export const openAllFilesAccess = ofPhone?.openAllFilesAccess;

export const explorerOfPhone: Explorer | undefined = ofPhone ? explorerOf(ofPhone) : undefined;
