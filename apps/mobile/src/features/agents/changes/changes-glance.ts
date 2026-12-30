import { plural } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { GitCompare } from '@tamagui/lucide-icons';

import type { Glance } from '../glances/glance';
import { openChanges } from '../open-agent';

import { useFolderChanges } from './change-queries';
import { countOfFiles, filesText } from './counts';
import { everything } from './ranges';

const aMinute = 60_000;

export function useChangesGlance(session: AgentSession): Glance | undefined {
  const { data } = useFolderChanges(session, everything, { lookAgainAfter: aMinute });
  const count = data && !data.obstacle ? countOfFiles(data) : 0;
  if (count === 0 || session.question) return undefined;
  return {
    name: 'changes',
    icon: GitCompare,
    count,
    inShort: filesText(count),
    words: plural(count, { one: '# file changed', other: '# files changed' }),
    onPress: () => openChanges(session.id),
  };
}
