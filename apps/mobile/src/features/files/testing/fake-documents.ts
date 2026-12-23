import { File } from 'expo-file-system';
import type { Documents, PickedDocument } from 'tsynapse-native';

import type { NativeDigest } from '../on-device/native-digest';
import { hashOf } from './content';

type Stored = {
  content: Uint8Array<ArrayBuffer>;
  modifiedAt: number | null;
  readonly name: string;
  readonly lasts: boolean;
};

const stored = new Map<string, Stored>();
const permissions = new Set<string>();
let nextPicks: string[] = [];
let hasRoom = true;

export const fakePhone = {
  reset: () => {
    stored.clear();
    permissions.clear();
    nextPicks = [];
    hasRoom = true;
  },
  store: (name: string, content: Uint8Array<ArrayBuffer>, details: Partial<Stored> = {}) => {
    const uri = `content://provider.test/document/${stored.size + 1}`;
    stored.set(uri, { name, content, modifiedAt: 1_000, lasts: true, ...details });
    return uri;
  },
  change: (uri: string, content: Uint8Array<ArrayBuffer>, modifiedAt = 2_000) => {
    Object.assign(find(uri), { content, modifiedAt });
  },
  remove: (uri: string) => stored.delete(uri),
  willPick: (...uris: readonly string[]) => {
    nextPicks = [...uris];
  },
  isFull: () => {
    hasRoom = false;
  },
  permissions,
};

function find(uri: string): Stored {
  const document = stored.get(uri);
  if (!document) throw new Error('The document is gone.');
  return document;
}

function take(uri: string): PickedDocument {
  const { name, content, modifiedAt, lasts } = find(uri);
  if (lasts) permissions.add(uri);
  return { uri, name, mediaType: null, sizeBytes: content.length, modifiedAt, lasts };
}

const documents: Documents = {
  pick: () => Promise.resolve(nextPicks.splice(0).map(take)),
  open: ({ uri, sizeBytes, modifiedAt }) => ({
    read: (offset, length) => {
      const document = stored.get(uri);
      const isSame =
        document?.content.length === sizeBytes &&
        (modifiedAt === null || document.modifiedAt === modifiedAt);
      if (!document || !isSame || !permissions.has(uri)) {
        return Promise.reject(new Error('The document changed or is gone.'));
      }
      return Promise.resolve(document.content.slice(offset, offset + length));
    },
    close: () => undefined,
  }),
  copy: (uri, target) => {
    if (!hasRoom) return Promise.reject(Object.assign(new Error('full'), { code: 'ERR_NO_ROOM' }));
    new File(target).writeSync(find(uri).content);
    return Promise.resolve();
  },
  giveBack: (uri) => permissions.delete(uri),
  giveBackAllBut: (kept) => {
    for (const uri of permissions) if (!kept.includes(uri)) permissions.delete(uri);
  },
};

export const tsynapseNative = { documents };

export function openDigest(uri: string): NativeDigest {
  const content = uri.startsWith('content:') ? find(uri).content : new File(uri).bytesSync();
  let hashed = 0;
  return {
    next: (length) => {
      hashed = Math.min(content.length, hashed + length);
      return Promise.resolve(hashed);
    },
    finish: () => hashOf(content),
    close: () => undefined,
  };
}
