import { t } from '@lingui/core/macro';
import type { AgentApprovalRule } from '@tsynapse/api';
import { Trash2 } from '@tamagui/lucide-icons';
import { IconButton, Text } from '@tsynapse/ui';
import { LinedRow } from '@tsynapse/ui/show/line';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { View, YStack } from 'tamagui';

import { NeedsUpdate } from '@/components/needs-update';
import { PlainText } from '@/components/plain-text-view';
import { GroupedList } from '@/queries/grouped-list';
import { useNow } from '@/time/use-now';

import { whoIsOlder } from '../changes/change-queries';
import { useComputers } from '../use-computers';

import { useAllowedCommands, useAskAgain } from './always-queries';
import { placeOf, usesOf } from './always-words';

type RowProps = {
  readonly rule: AgentApprovalRule;
  readonly computer: string;
  readonly now: number;
};

function AllowedCommand({ rule, computer, now }: RowProps) {
  const { mutate, isPending } = useAskAgain(rule.id);
  return (
    <LinedRow gap="$2" pr="$2" py="$2">
      <YStack flex={1} minW={0} gap="$1">
        <PlainText code fontSize="$3">
          {rule.line}
        </PlainText>
        <PlainText fontSize="$2" color="$textMuted">
          {placeOf(rule, computer)}
        </PlainText>
        <Text fontSize="$2" color="$textMuted">
          {usesOf(rule, now)}
        </Text>
      </YStack>
      <IconButton
        label={t`Ask again about ${{ line: rule.line }}`}
        icon={Trash2}
        busy={isPending}
        disabled={isPending}
        onPress={() => mutate()}
      />
    </LinedRow>
  );
}

export function AllowedCommandsScreen() {
  const query = useAllowedCommands();
  const { nameOf } = useComputers();
  const now = useNow();
  if (whoIsOlder(query.error)) return <NeedsUpdate />;
  return (
    <View flex={1} bg="$background">
      <GroupedList
        query={query}
        loading={t`Loading the allowed commands…`}
        shape={<SkeletonGroup rows={3} end={20} />}
        failed={t`Could not load the allowed commands`}
        empty={{
          title: t`Every command asks`,
          message: t`On your phone, choose “Always…” when an agent asks for one, and it appears here.`,
          isPlain: true,
        }}
        keyOf={({ id }) => id}
        renderItem={(rule) => (
          <AllowedCommand rule={rule} computer={nameOf(rule.nodeId)} now={now} />
        )}
      />
    </View>
  );
}
