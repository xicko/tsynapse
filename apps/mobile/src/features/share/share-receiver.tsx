import { plural, t } from '@lingui/core/macro';
import type { Api } from '@tsynapse/api';
import { useQueryClient, type QueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';
import { usePathname } from 'expo-router';
import { useEffect } from 'react';
import { tsynapseNative, type SharedContent, type ShareTarget } from 'tsynapse-native';

import { chosenFrom } from '@/features/files/on-device/picked-file';
import { usualKeepSeconds } from '@/features/files/keep-for';
import { rememberTarget } from '@/features/files/last-target';
import { sendFiles } from '@/features/files/send-files';
import type { TransferEngine } from '@/features/files/transfers/engine';
import { useTransferEngine } from '@/features/files/transfers/use-transfers';
import { useHub } from '@/hub/hub-session';
import { isLocked, useLockStore } from '@/lock/lock-store';
import { closeSheets } from '@/navigation/close-sheets';
import { openPage } from '@/navigation/places';

import { DirectTargets, recipientOf } from './direct-targets';
import { giveToDevices, pageIn, pictureIn, type Given } from './given';
import { openShareSheet } from './share-sheet';
import {
  clipboardTakesPictures,
  clipboardTakesTexts,
  hasAgents,
  hasPageComputers,
} from './what-can-take';

function tellLeftOut(count: number) {
  showToast({
    title: plural(count, { one: '# file was left out', other: '# files were left out' }),
    message: t`tsynapse takes up to 100 files at a time that it can read.`,
    tone: 'error',
  });
}

const tellCut = () =>
  showToast({
    title: t`Only the beginning arrived`,
    message: t`Android passes on at most 100,000 characters of a text. Share a longer one as a file.`,
    tone: 'error',
  });

const tellFailure = () => {
  showToast({ title: t`Could not open what was shared`, tone: 'error' });
};

async function takeAll(share: ShareTarget): Promise<readonly SharedContent[]> {
  const shared = await share.take();
  return shared ? [shared, ...(await takeAll(share))] : [];
}

const linesOf = (lines: readonly (string | null)[]) => lines.filter(Boolean).join('\n');

function givenIn(shared: readonly SharedContent[]): Given {
  const free = shared.filter(({ target }) => !target);
  const alone = free.filter(({ files }) => files.length === 0);
  const captions = free.filter(({ files }) => files.length > 0);
  return {
    files: free.flatMap(({ files }) => files),
    text: linesOf(alone.flatMap(({ title, text }) => [title, text])),
    words: linesOf(alone.map(({ text }) => text)),
    isCut: free.some(({ isCut }) => isCut),
    caption: linesOf(captions.map(({ text }) => text)),
  };
}

type Receiver = {
  readonly share: ShareTarget;
  readonly api: Api;
  readonly hubUrl: string;
  readonly engine: TransferEngine;
  readonly queryClient: QueryClient;
};

async function receive({ share, api, hubUrl, engine, queryClient }: Receiver) {
  const shared = await takeAll(share);
  const aimed = shared.flatMap(({ files, target }) => (target ? [{ files, target }] : []));
  const given = givenIn(shared);
  const leftOut = shared.reduce((sum, content) => sum + content.leftOut, 0);
  if (leftOut > 0) tellLeftOut(leftOut);
  if (given.isCut) tellCut();
  for (const { files: sent, target } of aimed) {
    const recipient = recipientOf(target);
    rememberTarget(hubUrl, recipient);
    void sendFiles(engine, sent.map(chosenFrom), { keepSeconds: usualKeepSeconds, recipient });
  }
  const hasGiven = given.files.length > 0 || given.text !== '';
  const isSending = aimed.some((content) => content.files.length > 0);
  if (!hasGiven && !isSending) return;
  const asked = { api, hubUrl, queryClient };
  const [withAgents, withComputers, withClipboard] = await Promise.all([
    hasGiven && hasAgents(asked),
    pageIn(given) !== undefined && hasPageComputers(asked),
    given.files.length > 0
      ? pictureIn(given) !== undefined && clipboardTakesPictures(asked)
      : given.words !== '' && !given.isCut && clipboardTakesTexts(asked),
  ]);
  await closeSheets();
  if (isSending) openPage({ pathname: '/storage', params: { tab: 'sent' } });
  if (!hasGiven) return;
  if (withAgents || withComputers || withClipboard) {
    openShareSheet({ given, withAgents, withClipboard });
    return;
  }
  giveToDevices(hubUrl, given);
}

export function ShareReceiver() {
  const { api, hubUrl } = useHub();
  const engine = useTransferEngine();
  const queryClient = useQueryClient();
  const firstScreenIsOpen = usePathname() !== '/';
  const locked = useLockStore(isLocked);

  useEffect(() => {
    const { share } = tsynapseNative;
    if (!share || !firstScreenIsOpen || locked) return;
    let receiving = Promise.resolve();
    const next = () => {
      receiving = receiving
        .then(() => receive({ share, api, hubUrl, engine, queryClient }))
        .catch(tellFailure);
    };
    next();
    return share.onShared(next);
  }, [api, hubUrl, engine, queryClient, firstScreenIsOpen, locked]);

  return tsynapseNative.share ? <DirectTargets share={tsynapseNative.share} /> : null;
}
