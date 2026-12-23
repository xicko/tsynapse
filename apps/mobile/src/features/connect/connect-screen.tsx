import { LoadingState } from '@tsynapse/ui';
import { useEffect, useState } from 'react';
import { Platform } from 'react-native';
import { KeyboardAwareScrollView } from 'react-native-keyboard-controller';
import { H4, Text, View, YStack } from 'tamagui';

import { findShell } from '@/desktop/shell';
import { findHubProblem } from '@/hub/check-hub';
import { useHubStore } from '@/hub/hub-store';

import { HubAddressForm } from './hub-address-form';

function servingOrigin(): string | undefined {
  if (Platform.OS !== 'web' || findShell()) return undefined;
  const { origin } = window.location;
  return origin.startsWith('http') ? origin : undefined;
}

function useServingHub(onFound: (hubUrl: string) => void): boolean {
  const [looking, setLooking] = useState(() => servingOrigin() !== undefined);

  useEffect(() => {
    const origin = servingOrigin();
    if (origin === undefined) return undefined;
    const controller = new AbortController();
    findHubProblem(origin, controller.signal).then(
      (problem) => {
        if (problem === undefined) onFound(origin);
        else setLooking(false);
      },
      () => undefined,
    );
    return () => controller.abort();
  }, [onFound]);

  return looking;
}

export function ConnectScreen() {
  const saveHubUrl = useHubStore((state) => state.saveHubUrl);
  const looking = useServingHub(saveHubUrl);

  if (looking) return <LoadingState message="Looking for the hub…" />;
  return (
    <View flex={1} bg="$background">
      <KeyboardAwareScrollView
        keyboardShouldPersistTaps="handled"
        contentContainerStyle={{ flexGrow: 1, justifyContent: 'center', alignItems: 'center' }}
      >
        <YStack width="100%" maxW={480} p="$5" gap="$5">
          <YStack gap="$2">
            <H4>Connect to your hub</H4>
            <Text color="$textMuted">
              tsynapse talks to one hub on your tailnet. Connect this device to Tailscale first.
            </Text>
          </YStack>
          <HubAddressForm submitLabel="Connect" onConnected={saveHubUrl} />
        </YStack>
      </KeyboardAwareScrollView>
    </View>
  );
}
