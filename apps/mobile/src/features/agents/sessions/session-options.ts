import type { Api } from '@tsynapse/api';
import { queryOptions } from '@tanstack/react-query';

import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';

export const sessionOptions = (api: Api, sessionId: string) =>
  queryOptions({
    queryKey: agentKeys.session(sessionId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/agent-sessions/{sessionId}', { params: { path: { sessionId } }, signal })),
  });
