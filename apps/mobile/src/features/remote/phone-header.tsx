import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { ChevronDown } from '@tamagui/lucide-icons';
import {
  type BadgeTone,
  Button,
  oneLineOrTwo,
  Reveal,
  showMenu,
  StatusDot,
  Text,
} from '@tsynapse/ui';
import { Waiting } from '@tsynapse/ui/show/waiting';
import { useIsFocused } from 'expo-router';
import { View, XStack, YStack } from 'tamagui';

import { columnWidths } from '@/components/page-column';
import { useHasSidebar } from '@/navigation/layout-store';

import { usePhonesOnCable } from './adb-connections';
import { ObstacleLine } from './obstacle-line';
import { phoneChoices, phonesTitle } from './phone-choices';
import { usePhoneConnection, type PhoneConnection } from './phone-connection';

const tones: Readonly<Record<PhoneConnection['kind'], BadgeTone>> = {
  checking: 'neutral',
  connecting: 'neutral',
  ready: 'success',
  resting: 'neutral',
  missing: 'danger',
  unknown: 'neutral',
};

function shortText(connection: PhoneConnection): string {
  if (connection.kind === 'missing') return t`Not connected`;
  return connection.kind === 'unknown' ? t`Not known now` : connection.text;
}

function useChoice(phones: readonly Device[], chosenId: string | undefined) {
  const { phones: onCable, lookAgain } = usePhonesOnCable(useIsFocused());
  return (pressed: object) => {
    showMenu(phonesTitle, phoneChoices(phones, chosenId, onCable), pressed);
    lookAgain();
  };
}

type PhonesProps = { readonly phones: readonly Device[] };

export function ChooseDevice({ phones }: PhonesProps) {
  const choose = useChoice(phones, undefined);
  return (
    <View
      items="center"
      px="$3"
      py="$2"
      borderBottomWidth="$line.hairline"
      borderBottomColor="$borderColor"
    >
      <Button look="outline" iconAfter={ChevronDown} aria-haspopup="menu" onPress={choose}>
        {phonesTitle}
      </Button>
    </View>
  );
}

type PhoneHeaderProps = PhonesProps & { readonly device: Device };

export function PhoneHeader({ device, phones }: PhoneHeaderProps) {
  const connection = usePhoneConnection(device);
  const choose = useChoice(phones, device.id);
  const waits = connection.kind === 'connecting' || connection.kind === 'checking';
  const state = shortText(connection);
  const wide = useHasSidebar();
  return (
    <YStack borderBottomWidth="$line.hairline" borderBottomColor="$borderColor">
      <Button
        look="ghost"
        {...(wide ? { self: 'center', maxW: '100%' } : { rounded: 0 })}
        height="auto"
        minH="$8"
        py="$1.5"
        aria-label={t`Device: ${{ phone: device.displayName }}, ${state}`}
        aria-haspopup="menu"
        onPress={choose}
      >
        <XStack items="center" gap="$2.5" maxW="100%">
          <View width="$5" items="center">
            {waits ? <Waiting atOnce /> : <StatusDot tone={tones[connection.kind]} />}
          </View>
          <YStack shrink={1} minW={0}>
            <Text fontWeight="600" numberOfLines={1}>
              {device.displayName}
            </Text>
            <Text
              aria-live="polite"
              fontSize="$1"
              color="$textMuted"
              numberOfLines={oneLineOrTwo()}
            >
              {state}
            </Text>
          </YStack>
          <View shrink={0}>
            <ChevronDown size="$icon.standard" />
          </View>
        </XStack>
      </Button>
      <Reveal open={'wayOut' in connection}>
        {'wayOut' in connection ? (
          <YStack gap="$2" px="$3" pb="$2" width="100%" maxW={columnWidths.controls} self="center">
            <ObstacleLine text={connection.text} wayOut={connection.wayOut} />
            {connection.note ? (
              <Text fontSize="$1" color="$textMuted" select="text">
                {connection.note}
              </Text>
            ) : null}
          </YStack>
        ) : null}
      </Reveal>
    </YStack>
  );
}
