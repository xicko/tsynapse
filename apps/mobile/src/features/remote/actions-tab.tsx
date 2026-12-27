import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Button, scale, Section, Text } from '@tsynapse/ui';
import { Waiting } from '@tsynapse/ui/show/waiting';
import { KeyboardAwareScrollView } from 'react-native-keyboard-controller';
import { View, XStack } from 'tamagui';

import { PageColumn, spaceBelow } from '@/components/page-column';

import { useDeviceInput } from './device-input';
import { quickActionGroups, type QuickAction } from './quick-actions';
import { SendTextCard } from './send-text-card';
import { UnlockCard } from './unlock-card';

const column = { grow: 1, shrink: 1, flexBasis: 0 } as const;

type QuickActionButtonProps = {
  readonly action: QuickAction;
  readonly onPress: () => void;
};

function QuickActionButton({
  action: { label, name, icon: Icon },
  onPress,
}: QuickActionButtonProps) {
  return (
    <Button
      grow={1}
      height="auto"
      minH="$9"
      px="$1"
      py="$2"
      flexDirection="column"
      gap="$1"
      rounded="$4"
      aria-label={name ?? label}
      onPress={onPress}
    >
      <Icon size={scale.icon.large} />
      <Text fontSize="$1" text="center">
        {label}
      </Text>
    </Button>
  );
}

function SendingStatus({ sending }: { readonly sending: number }) {
  return (
    <View minH={scale.lineHeight[2]}>
      {sending > 0 ? (
        <Waiting label={sending > 1 ? t`Sending, ${sending} waiting…` : t`Sending…`} />
      ) : null}
    </View>
  );
}

export function ActionsTab({ device }: { readonly device: Device }) {
  const { send, sending } = useDeviceInput(device);
  return (
    <View flex={1}>
      <PageColumn kind="controls" pt="$2">
        <SendingStatus sending={sending} />
      </PageColumn>
      <KeyboardAwareScrollView keyboardShouldPersistTaps="handled" bottomOffset={80}>
        <PageColumn kind="controls" pb={spaceBelow} gap="$5">
          <SendTextCard device={device} />
          <UnlockCard device={device} />
          {quickActionGroups.map(({ title, rows }) => (
            <View key={title} role="group" aria-label={title}>
              <Section label={title}>
                {rows.map((row, rowIndex) => (
                  <XStack key={rowIndex} gap="$2">
                    {row.map((action, index) => (
                      <View key={action?.label ?? index} {...column}>
                        {action ? (
                          <QuickActionButton
                            action={action}
                            onPress={() => send(() => action.input)}
                          />
                        ) : null}
                      </View>
                    ))}
                  </XStack>
                ))}
              </Section>
            </View>
          ))}
        </PageColumn>
      </KeyboardAwareScrollView>
    </View>
  );
}
