import type { Api } from '@tsynapse/api';

import type { DesktopShell, FetchOrder } from '@/desktop/desktop-shell';
import { findShell } from '@/desktop/shell';
import { isWorthRetrying } from '@/hub/failure';
import { endsByItself } from '@/hub/let-pass';

import { throwIfAborted } from '../on-device/aborted';
import { downloadStore } from '../on-device/downloads';
import type { Patience } from './patience';
import { ShortPieceError, StoppedDownloadError, stops } from './problems';
import { newId, type DownloadRecord, type Phase } from './transfer';

export const fetchesHere = (): boolean => (downloadStore ?? findShell()) !== undefined;

const requestOf = ({ id, startedAt }: DownloadRecord) => `${id}-${startedAt}`;

function orderOf(record: DownloadRecord): FetchOrder {
  const { fileId, name, sizeBytes, sha256, folder, group } = record;
  return {
    id: newId('request'),
    request: requestOf(record),
    fileId,
    name,
    sizeBytes,
    sha256,
    folder,
    group: group && { key: group.key, name: group.name, count: group.count },
  };
}

type FetchWithShell = {
  readonly api: Api;
  readonly shell: DesktopShell;
  readonly signal: AbortSignal;
  readonly patience: Patience;
  readonly record: DownloadRecord;
  readonly save: (change: Partial<DownloadRecord>) => void;
  readonly show: (phase: Phase) => void;
};

const endings = {
  gone: stops.fileGone,
  damaged: stops.damaged,
  full: stops.computerFull,
  shut: stops.noDownloadFolder,
} as const;

export async function fetchWithShell(options: FetchWithShell): Promise<void> {
  const { api, shell, signal, patience, record, save, show } = options;
  const { fileId, sizeBytes } = record;

  async function fetchOnce() {
    const order = orderOf(record);
    const stop = () => void shell.stopDelivery(order.id);
    signal.addEventListener('abort', stop);
    try {
      return await shell.fetchFile(order, ({ doneBytes }) => {
        if (signal.aborted) return;
        if (doneBytes > 0) patience.progressed();
        save({ doneBytes });
        show({ name: 'moving' });
      });
    } catch {
      throwIfAborted(signal);
      return 'interrupted';
    } finally {
      signal.removeEventListener('abort', stop);
    }
  }

  async function whyNot(): Promise<unknown> {
    try {
      await api.GET('/files/{fileId}', { params: { path: { fileId } }, signal });
      return new ShortPieceError();
    } catch (error) {
      return error;
    }
  }

  show({ name: 'moving' });
  for (;;) {
    throwIfAborted(signal);
    const end = await fetchOnce();
    if (end === 'fetched') {
      save({ doneBytes: sizeBytes });
      return;
    }
    if (end !== 'away' && end !== 'interrupted') {
      if (end === 'gone' || end === 'damaged') save({ doneBytes: 0 });
      throw new StoppedDownloadError(endings[end]);
    }
    const reason = await whyNot();
    throwIfAborted(signal);
    const mayPass = isWorthRetrying(reason) || reason instanceof ShortPieceError;
    if (!mayPass) throw reason;
    if (!(await patience.canWaitAfter(reason))) throw new StoppedDownloadError(stops.notFetched);
  }
}

export async function forgetInShell(shell: DesktopShell, record: DownloadRecord): Promise<void> {
  await shell.forgetDownload(newId('request'), requestOf(record)).catch(endsByItself);
}
