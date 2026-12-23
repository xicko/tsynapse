import { showToast } from '@tsynapse/ui';
import { usePathname } from 'expo-router';
import { useEffect } from 'react';
import { tsynapseNative, type SharedContent, type ShareTarget } from 'tsynapse-native';

import { addToDraft } from '@/drafts/use-draft';
import { chosenFrom } from '@/features/files/on-device/picked-file';
import { openUploadSheet } from '@/features/files/open-upload-sheet';
import { useHub } from '@/hub/hub-session';
import { isLocked, useLockStore } from '@/lock/lock-store';
import { closeSheets } from '@/navigation/close-sheets';
import { openPage } from '@/navigation/places';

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

async function receive(share: ShareTarget, hubUrl: string) {
  const shared = await takeAll(share);
  const files = shared.flatMap((content) => content.files);
  const texts = shared.flatMap(({ text }) => text ?? []);
  const leftOut = shared.reduce((sum, content) => sum + content.leftOut, 0);
  if (leftOut > 0) tellLeftOut(leftOut);
  for (const text of texts) addToDraft(hubUrl, 'note', text);
  if (files.length === 0 && texts.length === 0) return;
  await closeSheets();
  openPage(files.length > 0 ? '/storage' : '/message');
  if (files.length > 0) openUploadSheet(files.map(chosenFrom));
}

export function ShareReceiver() {
  const { hubUrl } = useHub();
  const firstScreenIsOpen = usePathname() !== '/';
  const locked = useLockStore(isLocked);

  useEffect(() => {
    const { share } = tsynapseNative;
    if (!share || !firstScreenIsOpen || locked) return;
    let receiving = Promise.resolve();
    const next = () => {
      receiving = receiving.then(() => receive(share, hubUrl)).catch(tellFailure);
    };
    next();
    return share.onShared(next);
  }, [hubUrl, firstScreenIsOpen, locked]);

  return null;
}
