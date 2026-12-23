import { ApiError } from '@tsynapse/api';
import { Button, EmptyState } from '@tsynapse/ui';
import { router, useLocalSearchParams } from 'expo-router';
import { View } from 'tamagui';

import { useNow } from '@/features/devices/use-now';
import { QueryView } from '@/queries/query-view';

import { JobCard } from './job-card';
import { JobRuns } from './job-runs';
import { useJob } from './jobs-queries';

const listPath = '/crons';
const missing = [404, 422];

function leave() {
  if (router.canGoBack()) router.back();
  else router.replace(listPath);
}

export function JobScreen() {
  const { jobId } = useLocalSearchParams<{ jobId: string }>();
  const job = useJob(jobId);
  const now = useNow();

  if (job.error instanceof ApiError && missing.includes(job.error.status)) {
    return (
      <EmptyState title="This job is gone" message="It was deleted, or the link is old.">
        <Button onPress={() => router.replace(listPath)}>Go to crons</Button>
      </EmptyState>
    );
  }
  return (
    <View flex={1} bg="$background">
      <QueryView query={job} loading="Loading the job…" failed="Could not load the job">
        {(found) => (
          <JobRuns
            jobId={jobId}
            now={now}
            header={<JobCard job={found} now={now} onDeleted={leave} />}
          />
        )}
      </QueryView>
    </View>
  );
}
