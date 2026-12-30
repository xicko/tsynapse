import { t } from '@lingui/core/macro';
import type { ActOnAppInputBody, Api, Device, DeviceApp } from '@tsynapse/api';
import { queryOptions, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';

import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { failureLook } from '@/hub/show-failure';

import { useConnectionCheck } from './adb-connections';
import { remoteKeys } from './keys';
import { forgetAfter, remoteLimit } from './limits';
import { showObstacle } from './obstacles';

const listLastsFor = 60_000;

export type AppAction = ActOnAppInputBody['action'];

type Request = { readonly app: DeviceApp; readonly action: AppAction };

export const nameOf = ({ name, package: id }: DeviceApp) => name ?? id;

export function findApps(apps: readonly DeviceApp[], search: string): readonly DeviceApp[] {
  const wanted = search.trim().toLowerCase();
  if (wanted === '') return apps;
  return apps.filter(
    (app) =>
      nameOf(app).toLowerCase().includes(wanted) || app.package.toLowerCase().includes(wanted),
  );
}

const appsOptions = (api: Api, deviceId: string) =>
  queryOptions({
    queryKey: remoteKeys.apps(deviceId),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/devices/{deviceId}/apps', {
          params: { path: { deviceId } },
          signal,
          fetch: hubFetchWithin(remoteLimit),
        }),
      ),
  });

export function useApps(deviceId: string) {
  const { api } = useHub();
  return useQuery({
    ...appsOptions(api, deviceId),
    select: ({ items }) => items,
    staleTime: listLastsFor,
    retry: false,
  });
}

function doneMessage({ app, action }: Request, phone: string): string {
  const name = nameOf(app);
  switch (action) {
    case 'open':
      return t`${name} is open on ${phone}`;
    case 'stop':
      return t`${name} was stopped`;
    case 'info':
      return t`${phone} shows the page of ${name}`;
    case 'uninstall':
      return t`${name} was removed from ${phone}`;
  }
}

export function useActOnApp(device: Device) {
  const { id: deviceId, displayName } = device;
  const { api } = useHub();
  const queryClient = useQueryClient();
  const checkConnection = useConnectionCheck(deviceId);
  const { queryKey } = appsOptions(api, deviceId);
  const { mutate, isPending, variables } = useMutation({
    mutationKey: remoteKeys.appAction(deviceId),
    scope: { id: `adb-apps-${deviceId}` },
    gcTime: forgetAfter,
    mutationFn: async ({ app, action }: Request) => {
      await api.POST('/devices/{deviceId}/apps/{package}/actions', {
        params: { path: { deviceId, package: app.package } },
        body: { action },
        fetch: hubFetchWithin(remoteLimit),
      });
    },
    onSuccess: async (_done, request) => {
      showToast({ title: doneMessage(request, displayName) });
      if (request.action !== 'uninstall') return;
      await queryClient.cancelQueries({ queryKey });
      queryClient.setQueryData(
        queryKey,
        (list) =>
          list && {
            ...list,
            items: list.items.filter((app) => app.package !== request.app.package),
          },
      );
    },
    onError: (error, { app }) =>
      showObstacle(
        failureLook(t`Nothing was done with ${{ name: nameOf(app) }}`, error, t`Not confirmed`),
        error,
        device,
        api,
      ),
    onSettled: (_done, error) => checkConnection(error),
  });
  return {
    act: (app: DeviceApp, action: AppAction) => mutate({ app, action }),
    running: isPending ? variables : undefined,
  };
}
