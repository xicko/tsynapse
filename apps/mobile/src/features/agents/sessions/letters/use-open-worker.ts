import { t } from '@lingui/core/macro';
import { ArrowUpRight } from '@tamagui/lucide-icons';
import type { QuietAction } from '@tsynapse/ui/content/quiet-actions';

import { useProjectSessions } from '../../projects/project-queries';
import { useSession } from '../session-queries';

type Opened = {
  readonly managerId: string | undefined;
  readonly handle: string;
  readonly name: string;
  readonly onOpen: (sessionId: string) => void;
};

export function useOpenWorker({
  managerId,
  handle,
  name,
  onOpen,
}: Opened): QuietAction | undefined {
  const { data: manager } = useSession(managerId ?? '', managerId !== undefined);
  const projectId = manager?.projectId;
  const { data, isPending } = useProjectSessions(projectId ?? '', projectId !== undefined);
  const worker = data?.find(({ id }) => id.endsWith(handle));
  if (!handle || !projectId || (!worker && !isPending)) return undefined;
  return {
    name: 'open',
    words: t`Open its session`,
    label: t`Open the session of ${name}`,
    icon: ArrowUpRight,
    disabled: !worker,
    run: () => {
      if (worker) onOpen(worker.id);
    },
  };
}
