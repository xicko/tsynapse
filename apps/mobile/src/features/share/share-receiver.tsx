import { showToast } from '@tsynapse/ui';
import { usePathname } from 'expo-router';
import { useEffect } from 'react';
import { tsynapseNative, type SharedContent, type ShareTarget } from 'tsynapse-native';

import { addToDraft } from '@/drafts/use-draft';
import { chosenFrom } from '@/features/files/on-device/picked-file';
import { usualKeepSeconds } from '@/features/files/keep-for';
import { rememberTarget } from '@/features/files/last-target';
import { openUploadSheet } from '@/features/files/open-upload-sheet';
import { sendFiles } from '@/features/files/send-files';
import type { TransferEngine } from '@/features/files/transfers/engine';
import { useTransferEngine } from '@/features/files/transfers/use-transfers';
import { useHub } from '@/hub/hub-session';
import { isLocked, useLockStore } from '@/lock/lock-store';
import { closeSheets } from '@/navigation/close-sheets';
import { openPage } from '@/navigation/places';

import { DirectTargets, recipientOf } from './direct-targets';

function tellLeftOut(count: number) {
  showToast({
    title: count === 1 ? 'One file was left out' : `${count} files were left out`,
    message: 'tsynapse takes up to 100 files at a time that it can read.',
    tone: 'error',
  });
}

const tellFailure = () =>
  showToast({ title: 'What was shared could not be opened', tone: 'error' });

async function takeAll(share: ShareTarget): Promise<readonly SharedContent[]> {
  const shared = await share.take();
  return shared ? [shared, ...(await takeAll(share))] : [];
}

type Receiver = {
  readonly share: ShareTarget;
  readonly hubUrl: string;
  readonly engine: TransferEngine;
};

async function receive({ share, hubUrl, engine }: Receiver) {
  const shared = await takeAll(share);
  const aimed = shared.flatMap(({ files, target }) => (target ? [{ files, target }] : []));
  const files = shared.filter(({ target }) => !target).flatMap((content) => content.files);
  const texts = shared.flatMap(({ text }) => text ?? []);
  const leftOut = shared.reduce((sum, content) => sum + content.leftOut, 0);
  if (leftOut > 0) tellLeftOut(leftOut);
  for (const text of texts) addToDraft(hubUrl, 'note', text);
  for (const { files: sent, target } of aimed) {
    const recipient = recipientOf(target);
    rememberTarget(hubUrl, recipient);
    void sendFiles(engine, sent.map(chosenFrom), { keepSeconds: usualKeepSeconds, recipient });
  }
  const hasFiles = shared.some((content) => content.files.length > 0);
  if (!hasFiles && texts.length === 0) return;
  await closeSheets();
  openPage(hasFiles ? '/storage' : '/message');
  if (files.length > 0) openUploadSheet(files.map(chosenFrom));
}

export function ShareReceiver() {
  const { hubUrl } = useHub();
  const engine = useTransferEngine();
  const firstScreenIsOpen = usePathname() !== '/';
  const locked = useLockStore(isLocked);

  useEffect(() => {
    const { share } = tsynapseNative;
    if (!share || !firstScreenIsOpen || locked) return;
    let receiving = Promise.resolve();
    const next = () => {
      receiving = receiving.then(() => receive({ share, hubUrl, engine })).catch(tellFailure);
    };
    next();
    return share.onShared(next);
  }, [hubUrl, engine, firstScreenIsOpen, locked]);

  return tsynapseNative.share ? <DirectTargets share={tsynapseNative.share} /> : null;
}
