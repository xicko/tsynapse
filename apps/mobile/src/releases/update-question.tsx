import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';
import { getSheetStack } from '@tsynapse/ui/sheets';
import { usePathname, useUnstableGlobalHref } from 'expo-router';
import { useEffect, useMemo, useState } from 'react';
import { tsynapseNative, type AppUpdates } from 'tsynapse-native';

import type { DesktopPackage, DesktopShell, DesktopState } from '@/desktop/desktop-shell';
import { useDesktopStore } from '@/desktop/desktop-store';
import { findShell } from '@/desktop/shell';
import { useAsksHere } from '@/desktop/use-asks-here';
import { useAppVisible } from '@/features/agents/sessions/use-app-visible';
import { useAppTrial } from '@/features/hub-status/app-trial-queries';
import { isOwnWindow } from '@/navigation/own-window';
import { openSheet } from '@/sheets/open-sheet';

import { isQuiet } from './is-quiet';
import { ownRelease } from './own-release';
import { useReleasedApps } from './released-apps';
import {
  isBadTrial,
  offerOnAndroid,
  offerOnDesktop,
  useUpdateOfferStore,
  type Heard,
} from './update-offer';
import {
  forgetPlace,
  lastTook,
  mayAsk,
  noticeLater,
  rememberLater,
  rememberPlace,
} from './update-memory';
import { updateSheet } from './update-sheet';
import { useAppUpdate } from './use-app-update';
import { useCameToFront } from './use-came-to-front';
import { useLooks } from './use-looks';

const betweenTries = 3_000;

const isAsking = (): boolean => getSheetStack().some(({ id }) => id === updateSheet);

let isOpening = false;

async function ask() {
  if (isOpening) return;
  isOpening = true;
  useUpdateOfferStore.setState({ isShown: false });
  try {
    await openSheet(updateSheet);
  } finally {
    isOpening = false;
  }
  const { offer, isShown } = useUpdateOfferStore.getState();
  if (!offer || !isShown) return;
  rememberLater(offer.release);
  if (offer.phase === 'asks') offer.later();
}

function useKeptPlace() {
  const href = useUnstableGlobalHref();
  const isPressed = useUpdateOfferStore((store) => store.isPressed);
  const phase = useUpdateOfferStore(({ offer }) => offer?.phase);
  const comes = isPressed && (phase === 'downloads' || phase === 'installs');
  const fails = isPressed && phase === 'failed';
  useEffect(() => {
    if (comes) rememberPlace(href);
  }, [comes, href]);
  useEffect(() => {
    if (fails) forgetPlace();
  }, [fails]);
}

function useQuestion(heard: Heard, cameAt: number) {
  const pathname = usePathname();
  const isVisible = useAppVisible();
  const offer = useUpdateOfferStore((store) => store.offer);
  const release = offer?.phase === 'asks' ? offer.release : undefined;
  const putOffAt = offer?.putOffAt;

  useEffect(() => useUpdateOfferStore.getState().hear(heard), [heard]);
  useEffect(() => () => useUpdateOfferStore.getState().hear(undefined), []);
  useKeptPlace();

  useEffect(() => {
    if (!release || !isVisible) return undefined;
    const tryToAsk = () => {
      if (!mayAsk({ release, cameAt, putOffAt })) clearInterval(timer);
      else if (isQuiet(pathname)) void ask();
    };
    const timer = setInterval(tryToAsk, betweenTries);
    tryToAsk();
    return () => clearInterval(timer);
  }, [release, putOffAt, isVisible, cameAt, pathname]);

  useAsksHere(() => isVisible && (isAsking() || isQuiet(pathname)));
}

const withoutTrial = ['switched-off', 'put-off'];
const underWay = ['downloading', 'installing'];

function QuestionOnAndroid({ updates }: { readonly updates: AppUpdates }) {
  const { state } = useAppUpdate(updates);
  const step = state?.step ?? 'unknown';
  const needsTrial = withoutTrial.includes(step);
  const trial = useAppTrial(needsTrial);
  const mayFail = needsTrial && (trial.isPending || isBadTrial(trial.data?.state));
  const cameAt = useCameToFront();
  const heard = useMemo(
    () => (mayFail ? undefined : offerOnAndroid(state, updates)),
    [mayFail, state, updates],
  );
  useLooks({
    look: () => {
      if (!underWay.includes(step)) updates.look();
    },
    cameAt,
    own: ownRelease(),
  });
  useQuestion(heard, cameAt);
  return null;
}

function report(error: unknown) {
  const message = error instanceof Error ? error.message : t`Try it again.`;
  showToast({ title: t`Update`, message, tone: 'error' });
}

type OnDesktop = { readonly shell: DesktopShell; readonly state: DesktopState };

function useSizeHere({ package: offered, update }: DesktopState): number | undefined {
  const { data } = useReleasedApps(Boolean(offered) && 'release' in update);
  const isForHere = ({ os, arch, bundle }: DesktopPackage) =>
    os === offered?.os && arch === offered.arch && bundle === offered.bundle;
  return data?.apps?.find(isForHere)?.sizeBytes;
}

function QuestionOnDesktop({ shell, state }: OnDesktop) {
  const { update, release: own } = state;
  const [tookMillis] = useState(() => lastTook(own));
  const sizeBytes = useSizeHere(state);
  const cameAt = useCameToFront();
  const heard = useMemo(
    () => offerOnDesktop({ state, shell, report, sizeBytes, tookMillis }),
    [state, shell, sizeBytes, tookMillis],
  );
  const putOff = update.step === 'put-off' ? update.release : undefined;
  useEffect(() => {
    if (putOff) noticeLater(putOff);
  }, [putOff]);
  useLooks({
    look: () => {
      if (!underWay.includes(update.step)) shell.checkForUpdate().catch(report);
    },
    cameAt,
    own,
  });
  useQuestion(heard, cameAt);
  return null;
}

function WithDesktopState({ shell }: Pick<OnDesktop, 'shell'>) {
  const state = useDesktopStore((store) => store.state);
  return state ? <QuestionOnDesktop shell={shell} state={state} /> : null;
}

export function UpdateQuestion() {
  const shell = findShell();
  if (shell) return isOwnWindow() ? null : <WithDesktopState shell={shell} />;
  const { updates } = tsynapseNative;
  return updates ? <QuestionOnAndroid updates={updates} /> : null;
}
