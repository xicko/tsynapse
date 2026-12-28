import { t } from '@lingui/core/macro';
import type { RuleRun } from '@tsynapse/api';
import { Button, Text } from '@tsynapse/ui';
import { router, useLocalSearchParams } from 'expo-router';
import { LinedRow } from '@tsynapse/ui/show/line';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { View, XStack, YStack } from 'tamagui';

import { JobShape } from '@/features/jobs/job-shape';
import { BesideList } from '@/navigation/details/beside-list';
import { GroupedList } from '@/queries/grouped-list';
import { QueryView } from '@/queries/query-view';
import { useNow } from '@/time/use-now';

import { RuleCard } from './rule-card';
import { runStates, runTime } from './rule-words';
import { useRule, useRuleRuns } from './rules-queries';

const listPath = '/crons';

const showList = () => router.replace({ pathname: listPath, params: { tab: 'rules' } });

function goBack() {
  if (router.canGoBack()) router.back();
  else showList();
}

function RunRow({ run, now }: { readonly run: RuleRun; readonly now: number }) {
  const { label, color } = runStates[run.state];
  return (
    <LinedRow flexDirection="column" items="stretch" gap="$1">
      <XStack justify="space-between" flexWrap="wrap" gap="$2">
        <Text fontWeight="600" color={color}>
          {label}
        </Text>
        <Text fontSize="$2" color="$textMuted">
          {runTime(run, now)}
        </Text>
      </XStack>
      <Text select="text">{run.message}</Text>
    </LinedRow>
  );
}

type RulePageProps = {
  readonly ruleId: string;
  readonly onDelete: () => () => void;
  readonly leave: () => void;
};

export function RulePage({ ruleId, onDelete, leave }: RulePageProps) {
  const rule = useRule(ruleId);
  const runs = useRuleRuns(ruleId);
  const now = useNow();

  return (
    <View flex={1} bg="$background">
      <QueryView
        query={rule}
        loading={t`Loading the rule…`}
        shape={<JobShape />}
        failed={t`Could not load the rule`}
        gone={{
          title: t`This rule no longer exists`,
          message: t`It was deleted, or the link is old.`,
          children: <Button onPress={leave}>{t`Show all rules`}</Button>,
        }}
      >
        {(found) => (
          <GroupedList
            query={runs}
            header={
              <YStack pb="$4">
                <RuleCard rule={found} onDelete={onDelete} />
              </YStack>
            }
            loading={t`Loading its history…`}
            shape={<SkeletonGroup heading />}
            failed={t`Could not load the history`}
            empty={{
              title: t`It never ran`,
              message: t`What it does, and why not, appears here.`,
              isPlain: true,
            }}
            keyOf={(run) => run.id}
            groupsOf={(items) => [{ label: t`History`, items }]}
            renderItem={(run) => <RunRow run={run} now={now} />}
          />
        )}
      </QueryView>
    </View>
  );
}

export function RuleScreen() {
  const { ruleId } = useLocalSearchParams<{ ruleId: string }>();
  return (
    <BesideList list={listPath} itemId={ruleId} as="rule">
      <RulePage ruleId={ruleId} onDelete={() => goBack} leave={showList} />
    </BesideList>
  );
}
