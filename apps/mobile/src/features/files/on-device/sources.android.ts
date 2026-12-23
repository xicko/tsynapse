import {
  tsynapseNative,
  type Documents,
  type OpenDocument,
  type PickedDocument,
} from 'tsynapse-native';

import { digestOf } from './digest';
import { documentOf, forgetDocument, idsOfDocuments, keepDocument } from './kept-documents';
import { dropCopy, dropUnknownCopies, findCopy, placeForCopy } from './kept-copies';
import { FullDeviceError, UnreadableFileError, type ChosenFile, type UploadSource } from './types';

type ChooseOptions = { readonly multiple: boolean };

const inHand = new Set<PickedDocument>();

function documents(): Documents {
  if (!tsynapseNative.documents) throw new Error('This build cannot open files.');
  return tsynapseNative.documents;
}

function addressesInUse(): ReadonlySet<string> {
  const kept = idsOfDocuments().flatMap((transferId) => documentOf(transferId) ?? []);
  return new Set([...kept, ...inHand].map(({ uri }) => uri));
}

function giveBackUnlessUsed(uri: string): void {
  if (!addressesInUse().has(uri)) documents().giveBack(uri);
}

async function copy({ uri }: PickedDocument, transferId: string): Promise<void> {
  try {
    await documents().copy(uri, placeForCopy(transferId).uri);
  } catch (cause) {
    const isFull = cause instanceof Error && 'code' in cause && cause.code === 'ERR_NO_ROOM';
    throw isFull ? new FullDeviceError(cause) : new UnreadableFileError(cause);
  }
}

function chosenFrom(picked: PickedDocument): ChosenFile {
  const { uri, name, mediaType, sizeBytes, lasts } = picked;
  if (lasts) inHand.add(picked);
  return {
    name,
    mediaType: mediaType ?? undefined,
    sizeBytes,
    keep: async (transferId) => {
      dropSource(transferId);
      if (lasts) keepDocument(transferId, picked);
      else await copy(picked, transferId);
      inHand.delete(picked);
    },
    discard: () => {
      if (inHand.delete(picked)) giveBackUnlessUsed(uri);
    },
  };
}

export async function chooseFiles({ multiple }: ChooseOptions): Promise<readonly ChosenFile[]> {
  return (await documents().pick(multiple)).map(chosenFrom);
}

export function findSource(transferId: string): UploadSource | undefined {
  const document = documentOf(transferId);
  if (!document) return findCopy(transferId);
  let open: OpenDocument | undefined;
  return {
    read: async (start, end) => {
      try {
        open ??= documents().open(document);
        return await open.read(start, end - start);
      } catch (cause) {
        throw new UnreadableFileError(cause);
      }
    },
    digest: (options) => digestOf({ uri: document.uri, size: document.sizeBytes }, options),
  };
}

export function dropSource(transferId: string): void {
  dropCopy(transferId);
  const document = documentOf(transferId);
  if (!document) return;
  forgetDocument(transferId);
  giveBackUnlessUsed(document.uri);
}

export function dropUnknownSources(knownIds: ReadonlySet<string>): void {
  dropUnknownCopies(knownIds);
  for (const transferId of idsOfDocuments()) {
    if (!knownIds.has(transferId)) forgetDocument(transferId);
  }
  documents().giveBackAllBut([...addressesInUse()]);
}
