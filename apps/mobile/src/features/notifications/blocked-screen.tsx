import { t } from '@lingui/core/macro';
import type { NotificationRule } from '@tsynapse/api';
import { Plus, Trash2 } from '@tamagui/lucide-icons';
import { FloatingButton, FloatingButtons, IconButton, Text } from '@tsynapse/ui';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { View, XStack, YStack } from 'tamagui';

import { useTailnetDevices } from '@/features/devices/use-tailnet-devices';
import { PageAction } from '@/navigation/header-action';
import { useHasSidebar } from '@/navigation/layout-store';
import { GroupedList } from '@/queries/grouped-list';
import { withRows } from '@/queries/with-data';
import { openSheet } from '@/sheets/open-sheet';

import { useRemovals, useRules } from './rules-queries';

const kinds = { app: t`App`, text: t`Text` } as const;

const newRule = {
  label: t`Add a rule`,
  icon: Plus,
  onPress: () => void openSheet('notification-rule-sheet'),
};

type RuleRowProps = {
  readonly rule: NotificationRule;
  readonly scope: string | undefined;
  readonly onRemove: () => void;
};

function RuleRow({ rule, scope, onRemove }: RuleRowProps) {
  const { pattern } = rule;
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
        <Text>{pattern}</Text>
        <Text fontSize="$2" color="$textMuted">
          {scope ? `${kinds[rule.kind]} · ${scope}` : kinds[rule.kind]}
        </Text>
      </YStack>
      <IconButton label={t`Delete the rule for ${pattern}`} icon={Trash2} onPress={onRemove} />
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
        loading={t`Loading rules…`}
        shape={<SkeletonGroup rows={3} end={20} />}
        failed={t`Could not load the rules`}
        empty={{
          title: t`Nothing is blocked`,
          message: t`A rule keeps notifications of an app, or with a text, out of the list and off your devices.`,
        }}
        keyOf={(rule) => rule.id}
        renderItem={(rule) => (
          <RuleRow
            rule={rule}
            scope={rule.deviceId ? nameOf(rule.deviceId) : t`Every device`}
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
