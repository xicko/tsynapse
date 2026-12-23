import { Button } from '@tsynapse/ui';
import { H4, ScrollView, Spinner, Text, View, XStack, YStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';

import { useDeviceInput } from './device-input';
import { quickActionGroups, type QuickAction } from './quick-actions';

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
      {...column}
      height="auto"
      minH={70}
      px="$1"
      py="$2"
      flexDirection="column"
      gap="$1"
      rounded="$4"
      aria-label={name ?? label}
      onPress={onPress}
    >
      <Icon size={20} />
      <Text fontSize="$1" text="center">
        {label}
      </Text>
    </Button>
  );
}

function SendingStatus({ sending }: { readonly sending: number }) {
  return (
    <XStack role="status" height={20} items="center" gap="$2">
      {sending > 0 ? (
        <>
          <Spinner size="small" color="$color" />
          <Text fontSize="$2" color="$textMuted">
            {sending > 1 ? `Sending, ${sending} waiting…` : 'Sending…'}
          </Text>
        </>
      ) : null}
    </XStack>
  );
}

export function ActionsTab({ deviceId }: { readonly deviceId: string }) {
  const { send, sending } = useDeviceInput(deviceId);
  return (
    <View flex={1}>
      <PageColumn kind="controls" pt="$2">
        <SendingStatus sending={sending} />
      </PageColumn>
      <ScrollView>
        <PageColumn kind="controls" pb="$7" gap="$5">
          {quickActionGroups.map(({ title, rows }) => (
            <YStack key={title} role="group" aria-label={title} gap="$2">
              <H4 size="$4">{title}</H4>
              {rows.map((row, rowIndex) => (
                <XStack key={rowIndex} gap="$2">
                  {row.map((action, index) =>
                    action ? (
                      <QuickActionButton
                        key={action.name ?? action.label}
                        action={action}
                        onPress={() => send(() => action.input)}
                      />
                    ) : (
                      <View key={index} {...column} />
                    ),
                  )}
                </XStack>
              ))}
            </YStack>
          ))}
        </PageColumn>
      </ScrollView>
    </View>
  );
}
