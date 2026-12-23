import { tsynapseNative, type EndedTransfer, type NativeTransfers } from 'tsynapse-native';
import { createStore } from 'zustand/vanilla';

import { safeFileName } from '../on-device/safe-file-name';
import { FullDeviceError, UnreadableFileError, type ChosenFile } from '../on-device/types';
import { earlierTransfers, forgetEarlierTransfer } from './earlier-transfers';
import { downloadIdOf, type EngineOptions, type TransferEngine } from './engine';
import { transferFrom } from './native-transfer';
import { newId, type Transfer } from './transfer';

function nativeTransfers(): NativeTransfers {
  if (!tsynapseNative.transfers) throw new Error('This build cannot move files.');
  return tsynapseNative.transfers;
}

function pickedOf({ picked }: ChosenFile) {
  if (!picked) throw new UnreadableFileError();
  return picked;
}

async function readable(keep: Promise<void>): Promise<void> {
  try {
    await keep;
  } catch (cause) {
    const isFull = cause instanceof Error && 'code' in cause && cause.code === 'ERR_NO_ROOM';
    throw isFull ? new FullDeviceError(cause) : new UnreadableFileError(cause);
  }
}

export function createNativeEngine(options: EngineOptions): TransferEngine {
  const { hubUrl, onUploaded, onDownloaded, onTooLateToCancel } = options;
  const native = nativeTransfers();
  const store = createStore<{ readonly transfers: readonly Transfer[] }>(() => ({
    transfers: [],
  }));
  let subscriptions: readonly (() => void)[] = [];

  function show(transfers: ReturnType<NativeTransfers['list']>) {
    const ofThisHub = transfers.filter((transfer) => transfer.hubUrl === hubUrl);
    store.setState({ transfers: ofThisHub.map(transferFrom) });
  }

  function tell(ended: EndedTransfer) {
    if (ended.hubUrl !== hubUrl) return;
    const { name, recipientName, way, outcome } = ended;
    if (outcome === 'downloaded') onDownloaded(name);
    if (outcome === 'too-late') onTooLateToCancel(name);
    if (outcome === 'sent') {
      onUploaded({ name, recipientName: recipientName ?? undefined, way: way ?? undefined });
    }
  }

  async function handOver() {
    const earlier = earlierTransfers();
    try {
      await native.takeOver(earlier);
    } catch {
      return;
    }
    for (const { id } of earlier) forgetEarlierTransfer(id);
  }

  return {
    store,
    start: () => {
      for (const end of subscriptions) end();
      subscriptions = [native.onChanged(show), native.onEnded(tell)];
      show(native.list());
      void handOver();
    },
    stop: () => {
      for (const end of subscriptions) end();
      subscriptions = [];
    },
    wake: () => native.wake(),

    upload: (file, keepSeconds, recipient) =>
      readable(
        native.upload(newId('upload'), pickedOf(file), {
          keepSeconds: keepSeconds ?? null,
          recipientId: recipient?.id ?? null,
          recipientName: recipient?.name ?? null,
          throughHub: recipient?.way === 'hub',
        }),
      ),
    download: ({ id: fileId, name, mediaType, sizeBytes, sha256, recipientId = null }) => {
      const file = { fileId, name, mediaType, sizeBytes, sha256, recipientId };
      void native.download(downloadIdOf(fileId), { ...file, fileName: safeFileName(name) });
    },
    choose: (transferId, file) => readable(native.choose(transferId, pickedOf(file))),
    pause: (transferId) => void native.pause(transferId),
    resume: (transferId) => void native.resume(transferId),
    takeTheHub: (transferId) => void native.takeTheHub(transferId),
    allowMobileData: (transferId) => void native.allowMobileData(transferId),
    cancel: (transferId) => native.cancel(transferId),
  };
}
