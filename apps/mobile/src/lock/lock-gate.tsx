import { t } from '@lingui/core/macro';
import { Fingerprint } from '@tamagui/lucide-icons';
import { Button, showToast } from '@tsynapse/ui';
import { useEffect, useState, type ReactNode } from 'react';
import { AppState, Platform } from 'react-native';
import { View } from 'tamagui';
import { tsynapseNative } from 'tsynapse-native';

import { authenticate, deviceIsUnprotected } from './authenticate';
import { LockCover } from './lock-cover';
import { isLocked, useLockStore } from './lock-store';

async function tryUnlock() {
  if (await deviceIsUnprotected()) {
    useLockStore.getState().setLockEnabled(false);
    showToast({ title: t`Lock turned off`, message: t`This device has no screen lock.` });
    return;
  }
  await authenticate();
}

function LockScreen({ canAsk }: { readonly canAsk: boolean }) {
  useEffect(() => {
    if (canAsk && !useLockStore.getState().asking) void tryUnlock();
  }, [canAsk]);
  return (
    <View flex={1} items="center" justify="center" bg="$background">
      {canAsk ? (
        <Button icon={Fingerprint} onPress={() => void tryUnlock()}>
          {t`Unlock`}
        </Button>
      ) : null}
    </View>
  );
}

const timeNow = () => tsynapseNative.privacy?.timeSinceStart() ?? Date.now();

function followApp(): () => void {
  const { cover, leave, comeBack } = useLockStore.getState();
  const subscription = AppState.addEventListener('change', (state) => {
    if (state === 'background') leave(timeNow());
    else if (state === 'inactive') cover();
    else comeBack(timeNow());
  });
  return () => subscription.remove();
}

function NativeLockGate({ children }: { readonly children: ReactNode }) {
  const enabled = useLockStore((state) => state.lockEnabled);
  const lockAfter = useLockStore((state) => state.lockAfter);
  const locked = useLockStore(isLocked);
  const covered = useLockStore((state) => state.covered);
  const [started, setStarted] = useState(!locked);
  if (!locked && !started) setStarted(true);

  useEffect(followApp, []);
  useEffect(() => {
    const { privacy } = tsynapseNative;
    if (!enabled || !privacy) return undefined;
    privacy.hideContentInRecentApps(true);
    return () => privacy.hideContentInRecentApps(false);
  }, [enabled]);
  useEffect(() => {
    tsynapseNative.bubbles?.useLock(enabled ? lockAfter : null);
  }, [enabled, lockAfter]);

  if (!started) return <LockScreen canAsk={!covered} />;
  return (
    <>
      {children}
      {locked || (enabled && covered) ? (
        <LockCover>
          <LockScreen canAsk={locked && !covered} />
        </LockCover>
      ) : null}
    </>
  );
}

export function LockGate({ children }: { readonly children: ReactNode }) {
  return Platform.OS === 'web' ? children : <NativeLockGate>{children}</NativeLockGate>;
}
