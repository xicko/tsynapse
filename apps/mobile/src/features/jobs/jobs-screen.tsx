import { Plus } from '@tamagui/lucide-icons';
import { FloatingButton, FloatingButtons } from '@tsynapse/ui';
import { SheetManager } from '@tsynapse/ui/sheets';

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
  label: 'New job',
  icon: Plus,
  onPress: () => void openSheet('job-sheet'),
};

const noJob = {
  title: 'Choose a job',
  message: 'Its schedule and history appear here.',
};
const showNoJob = () => showItem(undefined);

export function JobsScreen() {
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
        loading="Loading jobs…"
        failed="Could not load jobs"
        empty={{
          title: 'No jobs yet',
          message:
            'A job sends a reminder, counts days, checks an address or gives an agent its prompt.',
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
