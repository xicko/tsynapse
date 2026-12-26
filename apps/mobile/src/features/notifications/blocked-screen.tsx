import type { NotificationRule } from '@tsynapse/api';
import { Plus, Trash2 } from '@tamagui/lucide-icons';
import { confirm, FloatingButton, FloatingButtons, IconButton } from '@tsynapse/ui';
import { Text, View, XStack, YStack } from 'tamagui';

import { PageAction } from '@/navigation/header-action';
import { useHasSidebar } from '@/navigation/layout-store';
import { GroupedList } from '@/queries/grouped-list';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';
import { withRows } from '@/queries/with-data';
import { openSheet } from '@/sheets/open-sheet';

import { useRemovals, useRules } from './rules-queries';

const kinds = { app: 'App', text: 'Text' } as const;

const newRule = {
  label: 'Add a rule',
  icon: Plus,
  onPress: () => void openSheet('notification-rule-sheet'),
};

type RuleRowProps = {
  readonly rule: NotificationRule;
  readonly scope: string | undefined;
  readonly onRemove: () => void;
};

function RuleRow({ rule, scope, onRemove }: RuleRowProps) {
  const remove = async () => {
    const agreed = await confirm({
      title: 'Delete this rule?',
      message: `Notifications with “${rule.pattern}” will be stored and pushed again.`,
      confirmLabel: 'Delete',
      destroys: true,
    });
    if (agreed) onRemove();
  };
  return (
    <XStack
      items="center"
      gap="$2"
      pl="$4"
      pr="$2"
      py="$2"
      borderTopWidth="$line.hairline"
      borderColor="$borderColor"
    >
      <YStack flex={1} minW={0}>
        <Text>{rule.pattern}</Text>
        <Text fontSize="$2" color="$textMuted">
          {scope ? `${kinds[rule.kind]} · ${scope}` : kinds[rule.kind]}
        </Text>
      </YStack>
      <IconButton
        label={`Delete the rule for ${rule.pattern}`}
        icon={Trash2}
        onPress={() => void remove()}
      />
    </XStack>
  );
}

export function BlockedScreen() {
  const rules = useRules();
  const { removed, remove } = useRemovals();
  const { nameOf } = useTailnetDevices();
  const wide = useHasSidebar();
  return (
    <View flex={1} bg="$background">
      <GroupedList
        query={withRows(
          rules,
          rules.data?.filter(({ id }) => !removed.has(id)),
        )}
        loading="Loading rules…"
        failed="Could not load the rules"
        empty={{
          title: 'Nothing is blocked',
          message:
            'A rule keeps notifications of an app, or with a text, out of the list and off your devices.',
        }}
        keyOf={(rule) => rule.id}
        renderItem={(rule) => (
          <RuleRow
            rule={rule}
            scope={rule.deviceId ? nameOf(rule.deviceId) : 'Every device'}
            onRemove={() => remove(rule.id)}
          />
        )}
      />
      {wide ? (
        <PageAction {...newRule} />
      ) : (
        <FloatingButtons>
          <FloatingButton {...newRule} />
        </FloatingButtons>
      )}
    </View>
  );
}
