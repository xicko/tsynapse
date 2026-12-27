import { t } from '@lingui/core/macro';
import { ApiError, type RuleRun } from '@tsynapse/api';
import { Button, EmptyState, Text } from '@tsynapse/ui';
import { router, useLocalSearchParams } from 'expo-router';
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
const missing = [404, 422];

const showList = () => router.replace({ pathname: listPath, params: { tab: 'rules' } });

function goBack() {
  if (router.canGoBack()) router.back();
  else showList();
}

function RunRow({ run, now }: { readonly run: RuleRun; readonly now: number }) {
  const { label, color } = runStates[run.state];
  return (
    <YStack px="$4" py="$3" gap="$1" borderTopWidth="$line.hairline" borderColor="$borderColor">
      <XStack justify="space-between" flexWrap="wrap" gap="$2">
        <Text fontWeight="600" color={color}>
          {label}
        </Text>
        <Text fontSize="$2" color="$textMuted">
          {runTime(run, now)}
        </Text>
      </XStack>
      <Text select="text">{run.message}</Text>
    </YStack>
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

  if (rule.error instanceof ApiError && missing.includes(rule.error.status)) {
    return (
      <EmptyState title={t`This rule is gone`} message={t`It was deleted, or the link is old.`}>
        <Button onPress={leave}>{t`Show all rules`}</Button>
      </EmptyState>
    );
  }
  return (
    <View flex={1} bg="$background">
      <QueryView
        query={rule}
        loading={t`Loading the rule…`}
        shape={<JobShape />}
        failed={t`Could not load the rule`}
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
            failed={t`Could not load its history`}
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
