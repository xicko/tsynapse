import { t } from '@lingui/core/macro';
import { holdsTypedText, showToast } from '@tsynapse/ui';
import { getSheetStack } from '@tsynapse/ui/sheets';
import { usePathname } from 'expo-router';
import { useEffect, useRef } from 'react';
import { tsynapseNative, type AppUpdates } from 'tsynapse-native';

import type { DesktopShell } from '@/desktop/desktop-shell';
import { useDesktopStore } from '@/desktop/desktop-store';
import { findShell } from '@/desktop/shell';
import { useAsksHere } from '@/desktop/use-asks-here';
import { useAppVisible } from '@/features/agents/sessions/use-app-visible';
import { isOwnWindow } from '@/navigation/own-window';
import { openSheet } from '@/sheets/open-sheet';

import {
  offerOnAndroid,
  offerOnDesktop,
  useUpdateOfferStore,
  type UpdateOffer,
} from './update-offer';
import { updateSheet } from './update-sheet';
import { useAppUpdate } from './use-app-update';

const pagesWithAKeyboard = ['/terminal', '/shell'];

function isBusyWithSomethingElse(pathname: string): boolean {
  return pagesWithAKeyboard.includes(pathname) || holdsTypedText() || getSheetStack().length > 0;
}

const isAsking = (): boolean => getSheetStack().some(({ id }) => id === updateSheet);

async function ask() {
  await openSheet(updateSheet);
  const { offer } = useUpdateOfferStore.getState();
  if (offer?.phase === 'asks') offer.later();
}

function useQuestion(offer: UpdateOffer | undefined) {
  const pathname = usePathname();
  const isVisible = useAppVisible();
  const asked = useRef<string>(undefined);
  const release = offer?.phase === 'asks' ? offer.release : undefined;

  useEffect(() => {
    const before = useUpdateOfferStore.getState().offer;
    useUpdateOfferStore.setState({ offer });
    if (!offer && before?.phase === 'asks') asked.current = undefined;
  }, [offer]);

  useEffect(() => {
    if (!release || !isVisible || asked.current === release) return;
    if (isBusyWithSomethingElse(pathname)) return;
    asked.current = release;
    void ask();
  }, [release, isVisible, pathname]);

  useAsksHere(() => isVisible && (isAsking() || !isBusyWithSomethingElse(pathname)));
}

function QuestionOnAndroid({ updates }: { readonly updates: AppUpdates }) {
  useQuestion(offerOnAndroid(useAppUpdate(updates).state, updates));
  return null;
}

function report(error: unknown) {
  const message = error instanceof Error ? error.message : t`Try it again.`;
  showToast({ title: t`Update`, message, tone: 'error' });
}

function QuestionOnDesktop({ shell }: { readonly shell: DesktopShell }) {
  useQuestion(
    offerOnDesktop(
      useDesktopStore((store) => store.state),
      shell,
      report,
    ),
  );
  return null;
}

export function UpdateQuestion() {
  const shell = findShell();
  if (shell) return isOwnWindow() ? null : <QuestionOnDesktop shell={shell} />;
  const { updates } = tsynapseNative;
  return updates ? <QuestionOnAndroid updates={updates} /> : null;
}
