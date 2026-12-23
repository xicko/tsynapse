import { ApiError } from '@tsynapse/api';

import { isUnreachable } from '@/hub/failure';
import { fetchWithoutRedirectsWithin } from '@/hub/hub-fetch';
import { unwrap } from '@/hub/unwrap';

import { throwIfAborted } from '../on-device/aborted';
import { UnreadableFileError } from '../on-device/types';
import { knownHash } from './check-source';
import { createShortPatience, untilAnswered, type Alarm } from './patience';
import { FileNeededError } from './problems';
import { sendChunks, type Reached } from './send-chunks';
import type { SendUpload } from './send-upload';
import { computerApi, introduce, mayReachComputers } from './straight-to-computer';
import { newId } from './transfer';

const fetch = fetchWithoutRedirectsWithin(20_000);

export type SendDirect = SendUpload & { readonly alarm: Alarm };

async function sendToComputer(options: SendDirect, recipientId: string): Promise<boolean> {
  const { api, source, signal, alarm, patience, record, save, show } = options;
  const { sizeBytes } = record();
  const sha256 = await knownHash(options, source);
  const directKey = record().directKey ?? newId('request');
  save({ directKey });

  show({ name: 'connecting' });
  const introduction = await untilAnswered(
    () => introduce(api, record(), { recipientId, directKey, sha256 }, signal),
    { signal, patience, isWorthRepeating: isUnreachable },
  );
  const computer = computerApi(introduction);
  const shortPatience = createShortPatience({ alarm, signal });
  const askOnce = async (uploadId: string): Promise<Reached> => {
    const params = { path: { uploadId } };
    const reached = await unwrap(computer.GET('/uploads/{uploadId}', { params, signal }));
    return { uploadId, offset: reached.receivedBytes, limit: reached.maxChunkBytes };
  };

  const reached = await askOnce(introduction.uploadId);
  throwIfAborted(signal);
  save({ way: 'direct', doneBytes: reached.offset });
  if (reached.offset >= sizeBytes) return true;
  if (!source) throw new FileNeededError();
  show({ name: 'moving' });
  const chunks = {
    api: computer,
    source,
    sizeBytes,
    signal,
    patience: shortPatience,
    fetch,
    ask: (uploadId: string) =>
      untilAnswered(() => askOnce(uploadId), { signal, patience: shortPatience }),
    onReached: (doneBytes: number) => {
      save({ doneBytes });
      show({ name: 'moving' });
    },
  };
  await sendChunks(chunks, reached);
  return true;
}

export async function arrivesDirectly(options: SendDirect): Promise<boolean> {
  const { recipientId, sizeBytes } = options.record();
  if (recipientId === undefined || sizeBytes === 0 || !mayReachComputers()) return false;
  try {
    return await sendToComputer(options, recipientId);
  } catch (error) {
    throwIfAborted(options.signal);
    if (error instanceof UnreadableFileError || error instanceof FileNeededError) throw error;
    return false;
  }
}

export async function cancelDirect(
  options: Pick<SendDirect, 'api' | 'signal' | 'record'>,
): Promise<'discarded' | 'too-late'> {
  const { api, signal, record } = options;
  const { recipientId, directKey, sha256 } = record();
  if (recipientId === undefined || directKey === undefined || sha256 === undefined) {
    return 'discarded';
  }
  try {
    const introduction = await introduce(api, record(), { recipientId, directKey, sha256 }, signal);
    const { uploadId } = introduction;
    const params = { path: { uploadId } };
    await computerApi(introduction).DELETE('/uploads/{uploadId}', { params, signal });
  } catch (error) {
    throwIfAborted(signal);
    return error instanceof ApiError && error.status === 409 ? 'too-late' : 'discarded';
  }
  return 'discarded';
}
