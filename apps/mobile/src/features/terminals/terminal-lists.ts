import type { Api, TmuxSessionList } from '@tsynapse/api';
import { queryOptions } from '@tanstack/react-query';

import { unwrap } from '@/hub/unwrap';

import { terminalKeys } from './keys';

export const terminalListOptions = (api: Api) =>
  queryOptions({
    queryKey: terminalKeys.list,
    queryFn: ({ signal }) => unwrap(api.GET('/terminals', { signal })),
  });

export const tmuxListOptions = queryOptions<TmuxSessionList>({ queryKey: terminalKeys.tmux });
