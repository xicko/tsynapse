import { t } from '@lingui/core/macro';
import { Clock, Plus, Workflow } from '@tamagui/lucide-icons';
import { FloatingButton, FloatingButtons, PageTabs, type PageTab } from '@tsynapse/ui';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { View } from 'tamagui';

import { useTabInAddress } from '@/components/tab-in-address';
import { useTellPart } from '@/features/agents/overview/part-on-screen';
import { RulesTab } from '@/features/rules/rules-tab';
import { useRules } from '@/features/rules/rules-queries';
import { isMissing } from '@/hub/is-missing';
import { useNewKey } from '@/keyboard/use-new-key';
import { HeaderAction } from '@/navigation/header-action';
import { useHasSidebar } from '@/navigation/layout-store';
import { leaveShown } from '@/navigation/details/leave-shown';
import { ListAndDetails } from '@/navigation/details/list-and-details';
import { showItem, useShownItem } from '@/navigation/details/shown-item';
import { GroupedList } from '@/queries/grouped-list';
import { openSheet } from '@/sheets/open-sheet';
import { useNow } from '@/time/use-now';

import { JobRow } from './job-row';
import { JobPage } from './job-screen';
import { jobGroups } from './job-text';
import { useJobs } from './jobs-queries';

const newJob = {
  label: t`New job`,
  icon: Plus,
  onPress: () => void openSheet('job-sheet'),
};

const noJob = {
  title: t`Choose a job`,
  message: t`Its schedule and history appear here.`,
};
const showNoJob = () => showItem(undefined);

function JobsTab() {
  useNewKey(newJob.onPress);
  const { shown, isShown } = useShownItem();
  const now = useNow();
  const wide = useHasSidebar();
  return (
    <ListAndDetails
      shown={shown}
      nothing={noJob}
      details={(id) => <JobPage jobId={id} onDelete={leaveShown} leave={showNoJob} />}
    >
      <GroupedList
        query={useJobs()}
        loading={t`Loading jobs…`}
        shape={<SkeletonGroup heading icon end={48} detail={2} />}
        failed={t`Could not load jobs`}
        empty={{
          title: t`No jobs yet`,
          message: t`A job sends a reminder, checks an address, runs a command or gives an agent its prompt.`,
        }}
        keyOf={(job) => job.id}
        groupsOf={jobGroups}
        renderItem={(job) => <JobRow job={job} now={now} shown={isShown(job.id)} />}
      />
      {wide ? (
        <HeaderAction {...newJob} />
      ) : (
        <FloatingButtons>
          <FloatingButton {...newJob} />
        </FloatingButtons>
      )}
    </ListAndDetails>
  );
}

type TabName = 'jobs' | 'rules';

const tabs: readonly PageTab<TabName>[] = [
  { name: 'jobs', label: t`Jobs`, icon: Clock },
  { name: 'rules', label: t`Rules`, icon: Workflow },
];

export function JobsScreen() {
  const knowsRules = !isMissing(useRules().error);
  const { shown: rule } = useShownItem('rule');
  const [tab, setTab] = useTabInAddress<TabName>(['jobs', 'rules'], () =>
    rule === undefined ? undefined : 'rules',
  );
  const rules = rule === undefined ? '/rules' : `/rules/${rule}`;
  useTellPart(tab === 'rules' ? rules : '/crons', '/crons');
  if (!knowsRules) return <JobsTab />;
  return (
    <View flex={1} bg="$background">
      <PageTabs label={t`What the hub does by itself`} tabs={tabs} selected={tab} onSelect={setTab}>
        {tab === 'rules' ? <RulesTab /> : <JobsTab />}
      </PageTabs>
    </View>
  );
}
