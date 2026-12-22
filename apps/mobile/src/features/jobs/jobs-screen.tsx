import { Plus } from '@tamagui/lucide-icons';
import { FloatingButton, FloatingButtons } from '@tsynapse/ui';
import { SheetManager } from 'react-native-actions-sheet';
import { View } from 'tamagui';

import { useNow } from '@/features/devices/use-now';
import { QueryList } from '@/queries/query-list';

import { JobCard } from './job-card';
import { useJobs } from './jobs-queries';

export function JobsScreen() {
  const now = useNow();
  return (
    <View flex={1} bg="$background">
      <QueryList
        query={useJobs()}
        loading="Loading jobs…"
        failed="Could not load jobs"
        empty={{
          title: 'No jobs yet',
          message: 'A job sends a reminder, counts days or checks an address on a schedule.',
        }}
        keyOf={(job) => job.id}
        spareEnd={72}
        renderItem={(job) => <JobCard opensHistory job={job} now={now} />}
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
