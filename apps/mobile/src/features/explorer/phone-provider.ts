import { tsynapseNative, type PhoneExplorer, type PhoneJob } from 'tsynapse-native';

import { readPartHere } from '@/features/files/on-device/read-part-here';

import { reasonOfPhone } from './phone-reasons';
import { mostInPage, startsLargest, type Changes, type Explorer, type Job } from './provider';
import type { Spot } from './spot';
import { toldLikeTheHub } from './troubles';

async function told<Data>(answer: Promise<Data>): Promise<Data> {
  try {
    return await answer;
  } catch (error) {
    throw toldLikeTheHub(error);
  }
}

const inOurWords = ({ problems, ...job }: PhoneJob): Job => ({
  ...job,
  problems: problems.map(({ path, code, reason }) => ({
    path,
    code,
    reason: reasonOfPhone(code, reason),
  })),
});

const changesOf = (phone: PhoneExplorer): Changes => ({
  makeFolder: ({ placeId, path }, name) => told(phone.makeFolder(placeId, path, name)),
  rename: ({ placeId, path }, name) => told(phone.rename(placeId, path, name)),
  start: async ({ kind, to, whenThere = 'ask', ...chosen }) => {
    if (kind === 'zip') throw new Error(reasonOfPhone('unsupported', ''));
    const target = to ? { to: { placeId: to.placeId, path: to.path } } : {};
    const job = { kind, whenThere, ...target };
    if ('items' in chosen) {
      return inOurWords(await told(phone.start({ ...job, items: chosen.items })));
    }
    const { mark: seenAt, ...folder } = chosen.allIn;
    return inOurWords(await told(phone.start({ ...job, allIn: { ...folder, seenAt } })));
  },
  jobs: async () => (await told(phone.jobs())).map(inOurWords),
  answer: (_, jobId, { whenThere, forAll }) => told(phone.answer(jobId, whenThere, forAll)),
  stop: (_, jobId) => told(phone.stop(jobId)),
  undo: async (_, jobId) => inOurWords(await told(phone.undo(jobId))),
  retry: undefined,
});

function explorerOf(phone: PhoneExplorer): Explorer {
  const address = ({ placeId, path }: Spot) => told(phone.addressOf(placeId, path));
  return {
    places: () => told(phone.places()),
    list: async ({ spot: { placeId, path }, sort, hidden, search }, cursor) => {
      const seenAt = new Date().toISOString();
      const descending = startsLargest(sort);
      const request = { placeId, path, sort, descending, hidden, limit: mostInPage };
      const more = { ...(search ? { search } : {}), ...(cursor ? { cursor } : {}) };
      const page = await told(phone.list({ ...request, ...more }));
      return cursor ? page : { ...page, mark: seenAt };
    },
    look: ({ placeId, path }) => told(phone.look(placeId, path)),
    changes: changesOf(phone),
    expectFiles: undefined,
    servers: undefined,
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
