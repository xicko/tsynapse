import { t } from '@lingui/core/macro';
import { Button } from '@tsynapse/ui';
import { router, Stack, useLocalSearchParams } from 'expo-router';
import { View } from 'tamagui';

import { BesideList } from '@/navigation/details/beside-list';
import { QueryView } from '@/queries/query-view';
import { useOpenedAsRead } from '@/reading/use-opened-as-read';
import { useNow } from '@/time/use-now';

import { isCommand } from './commands';
import { JobCard } from './job-card';
import { JobRuns } from './job-runs';
import { JobShape } from './job-shape';
import { useJob } from './jobs-queries';

const listPath = '/crons';

function goBack() {
  if (router.canGoBack()) router.back();
  else router.replace(listPath);
}

type JobPageProps = {
  readonly jobId: string;
  readonly onDelete: () => () => void;
  readonly leave: () => void;
};

export function JobPage({ jobId, onDelete, leave }: JobPageProps) {
  const job = useJob(jobId);
  const now = useNow();
  useOpenedAsRead({ keys: [`job:${jobId}`], at: job.data?.lastRun?.finishedAt });

  return (
    <View flex={1} bg="$background">
      <QueryView
        query={job}
        loading={t`Loading the job…`}
        shape={<JobShape />}
        failed={t`Could not load the job`}
        gone={{
          title: t`This job no longer exists`,
          message: t`It was deleted, or the link is old.`,
          children: <Button onPress={leave}>{t`Go to schedules`}</Button>,
        }}
      >
        {(found) => (
          <JobRuns
            job={found}
            now={now}
            header={<JobCard job={found} now={now} onDelete={onDelete} />}
          />
        )}
      </QueryView>
    </View>
  );
}

export function JobScreen() {
  const { jobId } = useLocalSearchParams<{ jobId: string }>();
  const job = useJob(jobId).data;
  return (
    <BesideList list={listPath} itemId={jobId}>
      <>
        {job && isCommand(job) ? <Stack.Screen options={{ title: t`Command` }} /> : null}
        <JobPage jobId={jobId} onDelete={() => goBack} leave={() => router.replace(listPath)} />
      </>
    </BesideList>
  );
}
