import { t } from '@lingui/core/macro';
import { LoadingState, Text } from '@tsynapse/ui';
import { useEffect, useState } from 'react';
import { Platform } from 'react-native';
import { KeyboardAwareScrollView } from 'react-native-keyboard-controller';
import { View, YStack } from 'tamagui';

import { findShell } from '@/desktop/shell';
import { findHubProblem } from '@/hub/check-hub';
import { useHubStore } from '@/hub/hub-store';
import { onlyWhenStopped } from '@/hub/let-pass';

import { FoundHubs } from './found-hubs';
import { HubAddressForm } from './hub-address-form';
import { useHubChange } from './use-hub-change';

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
    findHubProblem(origin, controller.signal).then((problem) => {
      if (problem === undefined) onFound(origin);
      else setLooking(false);
    }, onlyWhenStopped);
    return () => controller.abort();
  }, [onFound]);

  return looking;
}

export function ConnectScreen() {
  const saveHubUrl = useHubStore((state) => state.saveHubUrl);
  const looking = useServingHub(saveHubUrl);
  const { question, change } = useHubChange();

  if (looking) return <LoadingState message={t`Looking for the hub…`} />;
  if (question) return question;
  return (
    <View role="main" flex={1} bg="$background">
      <KeyboardAwareScrollView
        keyboardShouldPersistTaps="handled"
        contentContainerStyle={{ flexGrow: 1, justifyContent: 'center', alignItems: 'center' }}
      >
        <YStack width="100%" maxW="$width.narrow" p="$5" gap="$5">
          <YStack gap="$2">
            <Text role="heading" aria-level={1} fontSize="$7" fontWeight="700" letterSpacing="$7">
              {t`Connect to your hub`}
            </Text>
            <Text color="$textMuted">{t`Turn on Tailscale here first. A connected device shows a code under Settings, Hub, Connect another device.`}</Text>
          </YStack>
          <FoundHubs onConnected={change} />
          <HubAddressForm submitLabel={t`Connect`} onConnected={change} />
        </YStack>
      </KeyboardAwareScrollView>
    </View>
  );
}
