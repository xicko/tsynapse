import { t } from '@lingui/core/macro';
import type { Api, ChosenList, Device, DevicePackages } from '@tsynapse/api';
import { queryOptions, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';

import { deviceKeys } from '../keys';

const readingLimit = 270_000;

const pathOf = (deviceId: Device['id']) => ({ params: { path: { deviceId } } });

const readPrograms = (api: Api, deviceId: Device['id'], signal?: AbortSignal) =>
  unwrap(
    api.POST('/devices/{deviceId}/package-readings', {
      ...pathOf(deviceId),
      fetch: hubFetchWithin(readingLimit),
      ...(signal && { signal }),
    }),
  );

const programsOptions = (api: Api, deviceId: Device['id']) =>
  queryOptions({
    queryKey: deviceKeys.programs(deviceId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/devices/{deviceId}/packages', { ...pathOf(deviceId), signal })),
  });

export function usePrograms(deviceId: Device['id']) {
  const { api } = useHub();
  return useQuery(programsOptions(api, deviceId));
}

export function useReadPrograms(deviceId: Device['id']) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (): Promise<DevicePackages> => readPrograms(api, deviceId),
    onSuccess: (programs) =>
      queryClient.setQueryData(programsOptions(api, deviceId).queryKey, programs),
    onError: (error) => showFailure(t`Could not read the programs`, error),
  });
}

const lastsFor = 60_000;

export function useProgramsNow(deviceId: Device['id']) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useQuery({
    queryKey: deviceKeys.programsNow(deviceId),
    queryFn: async ({ signal }): Promise<DevicePackages> => {
      const read = await readPrograms(api, deviceId, signal);
      queryClient.setQueryData(programsOptions(api, deviceId).queryKey, read);
      return read;
    },
    staleTime: lastsFor,
    retry: false,
  });
}

export function useRememberedComputers() {
  const { api } = useHub();
  const query = useQuery({
    queryKey: deviceKeys.remembered,
    queryFn: ({ signal }) => unwrap(api.GET('/package-lists', { signal })),
    select: ({ items }) => items,
  });
  useTellMissing(query, t`programs of other computers`);
  return query;
}

export function useForgetPrograms() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (deviceId: Device['id']) =>
      ignoreMissing(api.DELETE('/devices/{deviceId}/packages', pathOf(deviceId))),
    onSettled: () => queryClient.invalidateQueries({ queryKey: deviceKeys.remembered }),
    onError: (error) => showFailure(t`Could not forget the list`, error),
  });
}

export function useWriteList(deviceId: Device['id']) {
  const { api } = useHub();
  return useMutation({
    mutationFn: (lists: readonly ChosenList[]) =>
      unwrap(
        api.POST('/devices/{deviceId}/package-files', {
          ...pathOf(deviceId),
          body: { lists: [...lists] },
        }),
      ),
  });
}
