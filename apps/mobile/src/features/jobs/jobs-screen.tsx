import { Plus } from '@tamagui/lucide-icons';
import { FloatingButton, FloatingButtons } from '@tsynapse/ui';
import { SheetManager } from 'react-native-actions-sheet';
import { View } from 'tamagui';

import { GroupedList } from '@/queries/grouped-list';
import { useNow } from '@/time/use-now';

import { JobRow } from './job-row';
import { jobGroups } from './job-text';
import { useJobs } from './jobs-queries';

export function JobsScreen() {
  const now = useNow();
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
        spareEnd={72}
        groupsOf={jobGroups}
        renderItem={(job) => <JobRow job={job} now={now} />}
      />
      <FloatingButtons>
        <FloatingButton
          label="New job"
          icon={Plus}
          onPress={() => void SheetManager.show('job-sheet')}
        />
      </FloatingButtons>
    </View>
  );
}
