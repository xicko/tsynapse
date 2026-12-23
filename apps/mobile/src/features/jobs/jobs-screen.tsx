import { Plus } from '@tamagui/lucide-icons';
import { FloatingButton, FloatingButtons } from '@tsynapse/ui';
import { SheetManager } from 'react-native-actions-sheet';
import { View } from 'tamagui';

import { HeaderAction } from '@/navigation/header-action';
import { useHasSidebar } from '@/navigation/layout-store';
import { GroupedList } from '@/queries/grouped-list';
import { useNow } from '@/time/use-now';

import { JobRow } from './job-row';
import { jobGroups } from './job-text';
import { useJobs } from './jobs-queries';

const newJob = {
  label: 'New job',
  icon: Plus,
  onPress: () => void SheetManager.show('job-sheet'),
};

export function JobsScreen() {
  const now = useNow();
  const wide = useHasSidebar();
  return (
    <View flex={1} bg="$background">
      <GroupedList
        query={useJobs()}
        loading="Loading jobs…"
        failed="Could not load jobs"
        empty={{
          title: 'No jobs yet',
          message: 'A job sends a reminder, counts days or checks an address on a schedule.',
        }}
        keyOf={(job) => job.id}
        spareEnd={wide ? 0 : 72}
        groupsOf={jobGroups}
        renderItem={(job) => <JobRow job={job} now={now} />}
      />
      {wide ? (
        <HeaderAction {...newJob} />
      ) : (
        <FloatingButtons>
          <FloatingButton {...newJob} />
        </FloatingButtons>
      )}
    </View>
  );
}
