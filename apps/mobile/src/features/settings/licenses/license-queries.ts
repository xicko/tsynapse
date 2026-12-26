import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { settingsKeys } from '../keys';

import { readOwnList } from './own-list';
import { readList, type Library } from './read-list';

export type Program = 'app' | 'tsyn';

const none: readonly Library[] = [];

export function useLicenses(program: Program) {
  const { api } = useHub();
  return useQuery({
    queryKey: settingsKeys.licenses(program),
    queryFn: async ({ signal }): Promise<readonly Library[]> => {
      if (program === 'tsyn')
        return readList((await unwrap(api.GET('/licenses', { signal }))).text);
      const list = await readOwnList();
      return list === undefined ? none : readList(list);
    },
    networkMode: program === 'app' ? 'always' : 'online',
    staleTime: Infinity,
  });
}
