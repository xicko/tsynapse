import { Button, EmptyState, Problem } from '@tsynapse/ui';
import { Redirect, router, useLocalSearchParams } from 'expo-router';
import type { ReactNode } from 'react';
import { Platform } from 'react-native';
import { Text } from 'tamagui';

import { parseHubAddress } from '@/hub/address';
import { useHubStore } from '@/hub/hub-store';
import { LockGate } from '@/lock/lock-gate';

import { useHubCheck } from './use-hub-check';

const phones = /Android|iPhone|iPad/i;

const goOn = () => router.replace('/');

function InBrowser() {
  if (!phones.test(navigator.userAgent)) return <Redirect href="/" />;
  const link = `tsynapse://connect?hub=${encodeURIComponent(window.location.origin)}`;
  return (
    <EmptyState
      title="Connect this phone"
      message="The app takes the address of the hub from here. If nothing opens, install the app first."
    >
      <Button look="primary" onPress={() => window.location.assign(link)}>
        Open in the app
      </Button>
      <Button look="outline" onPress={goOn}>
        Go on in the browser
      </Button>
    </EmptyState>
  );
}

function Question({ hubUrl }: { readonly hubUrl: string }) {
  const current = useHubStore((state) => state.hubUrl);
  const saveHubUrl = useHubStore((state) => state.saveHubUrl);
  const { checking, problem, check } = useHubCheck();

  const connect = async () => {
    const checked = await check(hubUrl);
    if (checked === undefined) return;
    saveHubUrl(checked);
    goOn();
  };

  const message = current
    ? `This device uses ${current} now. Drafts and unfinished transfers stay with that hub.`
    : 'Only connect to a hub that is yours. It gets the notifications and files you share.';
  return (
    <EmptyState title={current ? 'Use another hub?' : 'Connect to this hub?'} message={message}>
      <Text text="center" fontWeight="600" select="text">
        {hubUrl}
      </Text>
      {problem ? (
        <Problem text="center" maxW="$width.narrow">
          {problem}
        </Problem>
      ) : null}
      <Button look="primary" busy={checking} onPress={() => void connect()}>
        {checking ? 'Checking…' : 'Connect'}
      </Button>
      <Button look="outline" onPress={goOn}>
        {current ? 'Keep the current hub' : 'Not now'}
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
      <EmptyState title="This link names no hub" message="Show the code again and scan it.">
        <Button onPress={goOn}>Open the app</Button>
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
