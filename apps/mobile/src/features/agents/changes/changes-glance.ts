import { plural, t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { GitCompare, RotateCcw } from '@tamagui/lucide-icons';
import { useState } from 'react';

import type { Glance } from '../glances/glance';
import { openChanges } from '../open-agent';
import { useComputers } from '../use-computers';

import { useFolderChanges, whoIsOlder } from './change-queries';
import { countOfFiles, filesText } from './counts';
import { everything } from './ranges';
import { useLookAgainWhenBack } from './use-look-again';

const aMinute = 60_000;

export function useChangesGlance(session: AgentSession): Glance | undefined {
  const away = useComputers().get(session.nodeId)?.connected === false;
  const query = useFolderChanges(session, everything, { lookAgainAfter: aMinute });
  const { data, error, isFetching, refetch } = query;
  useLookAgainWhenBack(away, query);
  const [failedBefore, setFailedBefore] = useState(false);
  const failed = !data && (error ? !whoIsOlder(error) : failedBefore);
  if (failed !== failedBefore) setFailedBefore(failed);

  if (session.question) return undefined;
  if (failed && !away) {
    return {
      name: 'changes',
      icon: RotateCcw,
      inShort: t`Changes did not load`,
      words: t`Changes did not load. Try again`,
      failed: true,
      busy: isFetching,
      onPress: () => void refetch(),
    };
  }
  const count = data && !data.obstacle ? countOfFiles(data) : 0;
  if (count === 0) return undefined;
  return {
    name: 'changes',
    icon: GitCompare,
    count,
    inShort: filesText(count),
    words: plural(count, { one: '# file changed', other: '# files changed' }),
    onPress: () => openChanges(session.id),
  };
}
