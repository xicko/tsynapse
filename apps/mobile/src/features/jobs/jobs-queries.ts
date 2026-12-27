import { t } from '@lingui/core/macro';
import type { Api, CreateJobInputBody, Job, JobRun, UpdateJobInputBody } from '@tsynapse/api';
import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
} from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';
import { use } from 'react';

import { usePendingChanges } from '@/changes/use-pending-changes';
import { waitForHub } from '@/changes/waiting-change';
import { PageIsShown } from '@/events/shown-age';
import { useHub, type HubSession } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import type { Feed } from '@/queries/feed-pages';
import { listedItems, pagedQueryOptions, withoutItem, type Pages } from '@/queries/pages';
import { runMutation } from '@/queries/run-mutation';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agreesToRun } from './agrees-to-run';
import { jobKeys } from './keys';
import { explainOlderHub, orWithoutWake } from './without-wake';

const pageSize = 100;
const whileItBegins = 2_000;
const whileItLasts = 30_000;
const beginning = 60_000;

function lookAgainAfter(runs: readonly (JobRun | undefined)[]): number | false {
  const open = runs.filter((run) => run?.status === 'running' && !run.waitUntil);
  if (open.length === 0) return false;
  const newest = Math.max(...open.map((run) => Date.parse(run?.startedAt ?? '')));
  return Date.now() - newest < beginning ? whileItBegins : whileItLasts;
}

export function refreshJobs(queryClient: QueryClient): void {
  void queryClient.invalidateQueries({ queryKey: jobKeys.all });
}

export async function storeJob(queryClient: QueryClient, job: Job): Promise<void> {
  const list = { queryKey: jobKeys.list };
  const detail = { queryKey: jobKeys.detail(job.id) };
  await Promise.all([queryClient.cancelQueries(list), queryClient.cancelQueries(detail)]);
  queryClient.setQueriesData<Feed<Job>>(
    list,
    (jobs) =>
      jobs && {
        ...jobs,
        pages: jobs.pages.map((page) => ({
          ...page,
          items: page.items.map((item) => (item.id === job.id ? job : item)),
        })),
      },
  );
  queryClient.setQueryData(detail.queryKey, job);
}

export function useJobs() {
  const { api } = useHub();
  return useInfiniteQuery({
    ...pagedQueryOptions({
      queryKey: jobKeys.list,
      fetchPage: (cursor, signal) =>
        unwrap(api.GET('/jobs', { params: { query: { limit: pageSize, cursor } }, signal })),
    }),
    enabled: use(PageIsShown),
    refetchInterval: ({ state }) =>
      lookAgainAfter(
        state.data?.pages.flatMap(({ items }) => items.map(({ lastRun }) => lastRun)) ?? [],
      ),
  });
}

function knownJob(queryClient: QueryClient, jobId: string): Job | undefined {
  const lists = queryClient.getQueriesData<Pages<Job>>({ queryKey: jobKeys.list });
  return listedItems(lists).find(({ id }) => id === jobId);
}

export function useJob(jobId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useQuery({
    queryKey: jobKeys.detail(jobId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/jobs/{jobId}', { params: { path: { jobId } }, signal })),
    initialData: () => knownJob(queryClient, jobId),
    initialDataUpdatedAt: 0,
    enabled: use(PageIsShown),
    refetchInterval: ({ state }) => lookAgainAfter([state.data?.lastRun]),
  });
}

export function useJobRuns(jobId: string) {
  const { api } = useHub();
  return useInfiniteQuery({
    ...pagedQueryOptions({
      queryKey: jobKeys.runs(jobId),
      fetchPage: (cursor, signal) =>
        unwrap(
          api.GET('/jobs/{jobId}/runs', {
            params: { path: { jobId }, query: { cursor } },
            signal,
          }),
        ),
    }),
    enabled: use(PageIsShown),
    refetchInterval: ({ state }) => lookAgainAfter([state.data?.pages[0]?.items[0]]),
  });
}

export function useCreateJob() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (job: CreateJobInputBody) =>
      orWithoutWake(job, (body) => unwrap(api.POST('/jobs', { body }))).catch(explainOlderHub),
    onSettled: () => refreshJobs(queryClient),
  });
}

export function useChangeJob(jobId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (change: UpdateJobInputBody) =>
      orWithoutWake(change, (body) =>
        unwrap(api.PATCH('/jobs/{jobId}', { params: { path: { jobId } }, body })),
      ).catch(explainOlderHub),
    onSuccess: (job) => storeJob(queryClient, job),
    onSettled: () => refreshJobs(queryClient),
  });
}

type JobSwitchChange = {
  readonly jobId: string;
  readonly name: string;
  readonly enabled: boolean;
};

export function jobSwitch(session: HubSession) {
  const { api, queryClient } = session;
  return waitForHub(session, {
    mutationKey: jobKeys.enable,
    mutationFn: ({ jobId, enabled }: JobSwitchChange) =>
      unwrap(api.PATCH('/jobs/{jobId}', { params: { path: { jobId } }, body: { enabled } })),
    onSuccess: (saved) => storeJob(queryClient, saved),
    onError: (error, { name }) => showFailure(t`${name} was not changed`, error),
    onSettled: () => refreshJobs(queryClient),
  });
}

export function useJobSwitch(job: Job) {
  const { mutate } = useMutation({
    ...jobSwitch(useHub()),
    scope: { id: `job-switch-${job.id}` },
  });
  const unsaved = usePendingChanges<JobSwitchChange>(jobKeys.enable)
    .filter(({ values }) => values.jobId === job.id)
    .at(-1);
  const enabled = unsaved?.values.enabled ?? job.enabled;
  return {
    enabled,
    saving: unsaved !== undefined,
    toggle: () => mutate({ jobId: job.id, name: job.name, enabled: !enabled }),
  };
}

export function useDeleteJob(job: Job) {
  const { name } = job;
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: jobKeys.remove(job.id),
    mutationFn: (_goOn: (() => void) | undefined) =>
      ignoreMissing(api.DELETE('/jobs/{jobId}', { params: { path: { jobId: job.id } } })),
    onSuccess: async (_, goOn) => {
      await queryClient.cancelQueries({ queryKey: jobKeys.list });
      queryClient.setQueriesData({ queryKey: jobKeys.list }, withoutItem(job.id));
      goOn?.();
      showToast({ title: t`${name} deleted` });
    },
    onError: (error) => showFailure(t`${name} was not deleted`, error),
    onSettled: () => refreshJobs(queryClient),
  });
}

function runOptions(api: Api, queryClient: QueryClient, job: Job, waitHours?: number) {
  const { name } = job;
  const body = {
    ...(job.parameters.command?.asksFirst ? { confirmed: true } : {}),
    ...(waitHours ? { waitHours } : {}),
  };
  return {
    mutationKey: jobKeys.start(job.id),
    mutationFn: () =>
      unwrap(
        api.POST('/jobs/{jobId}/runs', {
          params: { path: { jobId: job.id } },
          ...(Object.keys(body).length > 0 ? { body } : {}),
        }),
      ),
    onSuccess: () => {
      showToast({
        title: waitHours ? t`${name} runs once its computer is there` : t`${name} started`,
      });
    },
    onError: (error: Error) => showFailure(t`${name} did not start`, error),
    onSettled: () => refreshJobs(queryClient),
  };
}

export function useRunJob(job: Job, waitHours?: number) {
  const { api } = useHub();
  return useSingleMutation(runOptions(api, useQueryClient(), job, waitHours));
}

export function useJobRunner(): (job: Job) => Promise<void> {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return async (job) => {
    if (await agreesToRun(job)) runMutation(queryClient, runOptions(api, queryClient, job));
  };
}
