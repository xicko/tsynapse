import type { NotificationRule } from '@tsynapse/api';
import { Plus, Trash2 } from '@tamagui/lucide-icons';
import { BottomSheet, Button, confirm, IconButton } from '@tsynapse/ui';
import type { SheetDefinition } from 'react-native-actions-sheet';
import { Text, View, XStack, YGroup, YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { QueryView } from '@/queries/query-view';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';
import { openSheet } from '@/sheets/open-sheet';

import { useRemovals, useRules } from './rules-queries';

const sheetId = 'notification-rules-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'notification-rules-sheet': SheetDefinition;
  }
}

const kinds = { app: 'App', text: 'Text' } as const;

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
    <XStack bg="$field" items="center" gap="$2" pl="$4" pr="$2" py="$2">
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

function RuleList() {
  const rules = useRules();
  const { removed, remove } = useRemovals();
  const { nameOf } = useTailnetDevices();
  const { hasNextPage, isFetchingNextPage, fetchNextPage } = rules;
  return (
    <QueryView
      query={rules}
      loading="Loading rules…"
      failed="Could not load the rules"
      fits="content"
    >
      {(all) => {
        const items = all.filter(({ id }) => !removed.has(id));
        return (
          <SheetScroll>
            {items.length === 0 ? (
              <Text color="$textMuted">
                Nothing is blocked. A rule keeps notifications of an app, or with a text, out of
                this list and off your devices.
              </Text>
            ) : (
              <YGroup gap="$0.5">
                {items.map((rule) => (
                  <RuleRow
                    key={rule.id}
                    rule={rule}
                    scope={rule.deviceId ? nameOf(rule.deviceId) : 'Every device'}
                    onRemove={() => remove(rule.id)}
                  />
                ))}
              </YGroup>
            )}
            {hasNextPage ? (
              <Button busy={isFetchingNextPage} onPress={() => void fetchNextPage()}>
                Load more
              </Button>
            ) : null}
          </SheetScroll>
        );
      }}
    </QueryView>
  );
}

async function addRule() {
  await openSheet('notification-rule-sheet');
  await openSheet(sheetId);
}

export function NotificationRulesSheet() {
  return (
    <BottomSheet id={sheetId} title="Block rules" inWideWindow="panel">
      <View minH={120}>
        <RuleList />
      </View>
      <Button look="primary" icon={Plus} onPress={() => void addRule()}>
        Add a rule
      </Button>
    </BottomSheet>
  );
}
