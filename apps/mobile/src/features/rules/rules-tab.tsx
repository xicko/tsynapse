import { t } from '@lingui/core/macro';
import { Plus } from '@tamagui/lucide-icons';
import { FloatingButton, FloatingButtons } from '@tsynapse/ui';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { router } from 'expo-router';

import { useNewKey } from '@/keyboard/use-new-key';
import { leaveShown } from '@/navigation/details/leave-shown';
import { ListAndDetails } from '@/navigation/details/list-and-details';
import { useShownItem } from '@/navigation/details/shown-item';
import { HeaderAction } from '@/navigation/header-action';
import { useHasSidebar } from '@/navigation/layout-store';
import { GroupedList } from '@/queries/grouped-list';
import { openSheet } from '@/sheets/open-sheet';
import { useNow } from '@/time/use-now';

import { RuleRow } from './rule-row';
import { RulePage } from './rule-screen';
import { ruleGroups } from './rule-words';
import { useRules } from './rules-queries';

const newRule = {
  label: t`New rule`,
  icon: Plus,
  onPress: () => void openSheet('rule-sheet'),
};

const noRule = {
  title: t`Choose a rule`,
  message: t`What it did, and why it did nothing, appears here.`,
};

const showNoRule = () => router.setParams({ rule: undefined });

export function RulesTab() {
  useNewKey(newRule.onPress);
  const { shown, isShown } = useShownItem('rule');
  const now = useNow();
  const wide = useHasSidebar();
  return (
    <ListAndDetails
      shown={shown}
      nothing={noRule}
      details={(id) => <RulePage ruleId={id} onDelete={leaveShown} leave={showNoRule} />}
    >
      <GroupedList
        query={useRules()}
        loading={t`Loading rules…`}
        shape={<SkeletonGroup heading icon end={48} detail={2} />}
        failed={t`Could not load the rules`}
        empty={{
          title: t`No rules yet`,
          message: t`For example: when your phone comes home, wake the computer.`,
        }}
        keyOf={(rule) => rule.id}
        groupsOf={ruleGroups}
        renderItem={(rule) => <RuleRow rule={rule} now={now} shown={isShown(rule.id)} />}
      />
      {wide ? (
        <HeaderAction {...newRule} />
      ) : (
        <FloatingButtons>
          <FloatingButton {...newRule} />
        </FloatingButtons>
      )}
    </ListAndDetails>
  );
}
