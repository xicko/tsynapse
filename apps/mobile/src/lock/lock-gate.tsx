import { Fingerprint } from '@tamagui/lucide-icons';
import { Button, showToast } from '@tsynapse/ui';
import { useEffect, type ReactNode } from 'react';
import { Platform } from 'react-native';
import { View } from 'tamagui';

import { authenticate, deviceIsUnprotected } from './authenticate';
import { useLockStore } from './lock-store';

async function tryUnlock() {
  const { setLockEnabled, unlock } = useLockStore.getState();
  if (await deviceIsUnprotected()) {
    setLockEnabled(false);
    showToast({ title: 'Lock turned off', message: 'This device has no screen lock.' });
    return;
  }
  if (await authenticate()) unlock();
}

function LockScreen() {
  useEffect(() => {
    void tryUnlock();
  }, []);
  return (
    <View flex={1} items="center" justify="center" bg="$background">
      <Button icon={Fingerprint} onPress={() => void tryUnlock()}>
        Unlock
      </Button>
    </View>
  );
}

export function LockGate({ children }: { readonly children: ReactNode }) {
  const locked = useLockStore((state) => state.lockEnabled && !state.unlocked);
  if (locked && Platform.OS !== 'web') return <LockScreen />;
  return children;
}
