import type { Api } from '@tsynapse/api';
import { queryOptions } from '@tanstack/react-query';

import { unwrap } from '@/hub/unwrap';

import { deviceKeys } from './keys';

export const deviceListOptions = (api: Api) =>
  queryOptions({
    queryKey: deviceKeys.list,
    queryFn: ({ signal }) => unwrap(api.GET('/devices', { signal })),
  });

export const deviceOptions = (api: Api, deviceId: string) =>
  queryOptions({
    queryKey: deviceKeys.detail(deviceId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/devices/{deviceId}', { params: { path: { deviceId } }, signal })),
  });
