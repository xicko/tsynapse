import {
  tsynapseNative,
  type EndedTransfer,
  type GroupOfFiles,
  type NativeTransfers,
} from 'tsynapse-native';
import { createStore } from 'zustand/vanilla';

import { safeFileName } from '../on-device/safe-file-name';
import { FullDeviceError, UnreadableFileError, type ChosenFile } from '../on-device/types';
import { earlierTransfers, forgetEarlierTransfer } from './earlier-transfers';
import type { EngineOptions, TransferEngine } from './engine';
import { createGroupSpeeds, noSpeeds } from './group-speeds';
import { transfersFrom } from './native-transfer';
import { newId, type SentGroup } from './transfer';

function nativeTransfers(): NativeTransfers {
  if (!tsynapseNative.transfers) throw new Error('This device cannot move files.');
  return tsynapseNative.transfers;
}

function pickedOf({ picked }: ChosenFile) {
  if (!picked) throw new UnreadableFileError();
  return picked;
}

function groupFor(group: SentGroup | undefined): GroupOfFiles | null {
  if (!group) return null;
  const { key, name, count, sizeBytes, fromFolder = false } = group;
  return { key, name, count, sizeBytes, fromFolder };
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
  const store: TransferEngine['store'] = createStore(() => ({
    transfers: [],
    speeds: noSpeeds,
  }));
  const speedsOf = createGroupSpeeds();
  let subscriptions: readonly (() => void)[] = [];

  function show(transfers: ReturnType<NativeTransfers['list']>) {
    const ofThisHub = transfersFrom(transfers.filter((transfer) => transfer.hubUrl === hubUrl));
    store.setState({ transfers: ofThisHub, speeds: speedsOf(ofThisHub) });
  }

  function tell(ended: EndedTransfer) {
    if (ended.hubUrl !== hubUrl) return;
    const { recipientName, way, outcome, group } = ended;
    const name = group?.name ?? ended.name;
    if (outcome === 'downloaded') onDownloaded(name);
    if (outcome === 'too-late') onTooLateToCancel(name);
    if (outcome === 'sent') {
      onUploaded({
        name,
        recipientName: recipientName ?? undefined,
        way: way ?? undefined,
        count: group?.count,
      });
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

    upload: (file, keepSeconds, recipient, { group, folder, key } = {}) =>
      readable(
        native.upload(newId('upload'), pickedOf(file), {
          keepSeconds: keepSeconds ?? null,
          recipientId: recipient?.id ?? null,
          recipientName: recipient?.name ?? null,
          toPhone: recipient?.way === 'hub',
          folder: folder ?? null,
          group: groupFor(group),
          key: key ?? null,
        }),
      ),
    download: (files, group) => {
      const wanted = files.map(({ id: fileId, name, recipientId, folder, ...file }) => ({
        ...{ fileId, name, fileName: safeFileName(name) },
        ...{ mediaType: file.mediaType, sizeBytes: file.sizeBytes, sha256: file.sha256 },
        ...{ recipientId: recipientId ?? null, folder: folder ?? null },
      }));
      void native.download(wanted, groupFor(group));
    },
    choose: (transferId, file) => readable(native.choose(transferId, pickedOf(file))),
    pause: (...transferIds) => void native.pause(transferIds),
    resume: (...transferIds) => void native.resume(transferIds),
    takeTheHub: (...transferIds) => void native.takeTheHub(transferIds),
    allowMobileData: (...transferIds) => void native.allowMobileData(transferIds),
    cancel: (...transferIds) => native.cancel(transferIds),
  };
}
