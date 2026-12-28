import { t } from '@lingui/core/macro';
import { Button, EmptyState, Problem, Text } from '@tsynapse/ui';
import { Redirect, router, useLocalSearchParams } from 'expo-router';
import type { ReactNode } from 'react';
import { Platform } from 'react-native';

import { parseHubAddress } from '@/hub/address';
import { useHubStore } from '@/hub/hub-store';
import { LockGate } from '@/lock/lock-gate';

import { useHubChange } from './use-hub-change';
import { useHubCheck } from './use-hub-check';

const phones = /Android|iPhone|iPad/i;

const goOn = () => router.replace('/');

function InBrowser() {
  if (!phones.test(navigator.userAgent)) return <Redirect href="/" />;
  const link = `tsynapse://connect?hub=${encodeURIComponent(window.location.origin)}`;
  return (
    <EmptyState
      title={t`Connect this phone`}
      message={t`The app takes the address of the hub from here. If nothing opens, install the app first.`}
    >
      <Button
        look="primary"
        onPress={() => window.location.assign(link)}
      >{t`Open in the app`}</Button>
      <Button look="outline" onPress={goOn}>{t`Continue in the browser`}</Button>
    </EmptyState>
  );
}

function Question({ hubUrl }: { readonly hubUrl: string }) {
  const current = useHubStore((state) => state.hubUrl);
  const { checking, problem, check } = useHubCheck();
  const { question, change } = useHubChange();

  const connect = async () => {
    const checked = await check(hubUrl);
    if (checked && (await change(checked))) goOn();
  };

  if (question) return question;
  const message = current
    ? t`This device uses ${current} now. Drafts and unfinished transfers are kept only if it is the same hub.`
    : t`Only connect to a hub that is yours. It gets the notifications and files you share.`;
  return (
    <EmptyState title={current ? t`Use another hub?` : t`Connect to this hub?`} message={message}>
      <Text text="center" fontWeight="600" select="text">
        {hubUrl}
      </Text>
      {problem ? (
        <Problem text="center" maxW="$width.narrow">
          {problem}
        </Problem>
      ) : null}
      <Button look="primary" busy={checking} onPress={() => void connect()}>
        {checking ? t`Checking…` : t`Connect`}
      </Button>
      <Button look="outline" onPress={goOn}>
        {current ? t`Keep the current hub` : t`Not now`}
      </Button>
    </EmptyState>
  );
}

function InApp(): ReactNode {
  const { hub } = useLocalSearchParams<{ hub?: string | string[] }>();
  const current = useHubStore((state) => state.hubUrl);
  const { url } = parseHubAddress(typeof hub === 'string' ? hub : '');
  if (url === undefined) {
    return (
      <EmptyState title={t`This link names no hub`} message={t`Show the code again and scan it.`}>
        <Button onPress={goOn}>{t`Open the app`}</Button>
      </EmptyState>
    );
  }
  return url === current ? <Redirect href="/" /> : <Question hubUrl={url} />;
}

export function JoinScreen() {
  if (Platform.OS === 'web') return <InBrowser />;
  return (
    <LockGate>
      <InApp />
    </LockGate>
  );
}
