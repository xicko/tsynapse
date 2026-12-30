import { t } from '@lingui/core/macro';
import type { NotificationRule } from '@tsynapse/api';
import { Plus, Trash2 } from '@tamagui/lucide-icons';
import { FloatingButton, FloatingButtons, IconButton, Text } from '@tsynapse/ui';
import { LinedRow } from '@tsynapse/ui/show/line';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { View, YStack } from 'tamagui';

import { useTailnetDevices } from '@/features/devices/use-tailnet-devices';
import { useNewKey } from '@/keyboard/use-new-key';
import { PageAction } from '@/navigation/header-action';
import { useHasSidebar } from '@/navigation/layout-store';
import { GroupedList } from '@/queries/grouped-list';
import { withRows } from '@/queries/with-data';
import { openSheet } from '@/sheets/open-sheet';

import { withTextIn } from './notification-text';
import { useRemovals, useRules } from './rules-queries';

const kinds = { app: t`App`, text: t`Text`, channel: t`Kind` } as const;

function wordsOf({ kind, pattern, appName, channelId, channelName, withText }: NotificationRule) {
  if (kind !== 'channel') return { title: withTextIn(pattern, withText), about: [kinds[kind]] };
  const title = withTextIn(channelName || channelId || pattern, withText);
  return { title, about: [kinds.channel, appName || pattern] };
}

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
  const { title, about } = wordsOf(rule);
  return (
    <LinedRow gap="$2" pr="$2" py="$2">
      <YStack flex={1} minW={0}>
        <Text>{title}</Text>
        <Text fontSize="$2" color="$textMuted">
          {[...about, scope, rule.onlyCollects && t`Only collected`].filter(Boolean).join(' · ')}
        </Text>
      </YStack>
      <IconButton label={t`Delete the rule for ${title}`} icon={Trash2} onPress={onRemove} />
    </LinedRow>
  );
}

export function BlockedScreen() {
  useNewKey(newRule.onPress);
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
