import type { NotificationRule } from '@tsynapse/api';
import { Plus, Trash2 } from '@tamagui/lucide-icons';
import { BottomSheet, confirm } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition } from 'react-native-actions-sheet';
import { Button, Spinner, Text, View, XStack, YGroup, YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { failureMessage } from '@/hub/failure';
import { QueryView } from '@/queries/query-view';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';

import { useDeleteRule, useRules } from './rules-queries';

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
};

function RuleRow({ rule, scope }: RuleRowProps) {
  const { mutate, isPending, error } = useDeleteRule(rule.id);
  const remove = async () => {
    const agreed = await confirm({
      title: 'Delete this rule?',
      message: `Notifications with “${rule.pattern}” will be stored and pushed again.`,
      confirmLabel: 'Delete',
    });
    if (agreed) mutate();
  };
  return (
    <XStack bg="$color3" items="center" gap="$2" pl="$4" pr="$2" py="$2">
      <YStack flex={1} minW={0}>
        <Text>{rule.pattern}</Text>
        <Text fontSize="$2" color="$color9">
          {scope ? `${kinds[rule.kind]} · ${scope}` : kinds[rule.kind]}
        </Text>
        {error ? (
          <Text role="alert" fontSize="$2" color="$red10">
            {`Not deleted: ${failureMessage(error)}`}
          </Text>
        ) : null}
      </YStack>
      <Button
        chromeless
        width={44}
        height={44}
        p={0}
        aria-label={`Delete the rule for ${rule.pattern}`}
        aria-busy={isPending}
        aria-disabled={isPending}
        disabled={isPending}
        icon={isPending ? <Spinner size="small" color="$color" /> : Trash2}
        onPress={() => void remove()}
      />
    </XStack>
  );
}

function RuleList() {
  const rules = useRules();
  const { nameOf } = useTailnetDevices();
  const { hasNextPage, isFetchingNextPage, fetchNextPage } = rules;
  return (
    <QueryView query={rules} loading="Loading rules…" failed="Could not load the rules">
      {(items) => (
        <SheetScroll>
          {items.length === 0 ? (
            <Text color="$color10">
              Nothing is blocked. A rule keeps notifications of an app, or with a text, out of this
              list and off your devices.
            </Text>
          ) : (
            <YGroup gap="$0.5">
              {items.map((rule) => (
                <RuleRow
                  key={rule.id}
                  rule={rule}
                  scope={rule.deviceId ? nameOf(rule.deviceId) : 'Every device'}
                />
              ))}
            </YGroup>
          )}
          {hasNextPage ? (
            <Button
              disabled={isFetchingNextPage}
              aria-busy={isFetchingNextPage}
              onPress={() => void fetchNextPage()}
            >
              Load more
            </Button>
          ) : null}
        </SheetScroll>
      )}
    </QueryView>
  );
}

export function NotificationRulesSheet() {
  return (
    <BottomSheet id={sheetId} title="Block rules">
      <View minH={120}>
        <RuleList />
      </View>
      <Button
        themeInverse
        icon={Plus}
        onPress={() => void SheetManager.show('notification-rule-sheet')}
      >
        Add a rule
      </Button>
    </BottomSheet>
  );
}
