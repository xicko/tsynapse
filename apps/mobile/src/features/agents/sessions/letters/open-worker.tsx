import { t } from '@lingui/core/macro';
import { ArrowUpRight } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

import { useProjectSessions } from '../../projects/project-queries';
import { useSession } from '../session-queries';

type OpenWorkerProps = {
  readonly managerId: string;
  readonly handle: string;
  readonly name: string;
  readonly onOpen: (sessionId: string) => void;
};

function OpenFound({
  projectId,
  handle,
  name,
  onOpen,
}: Omit<OpenWorkerProps, 'managerId'> & {
  readonly projectId: string;
}) {
  const { data, isPending } = useProjectSessions(projectId);
  const worker = data?.find(({ id }) => id.endsWith(handle));
  if (!worker && !isPending) return null;
  return (
    <Button
      self="flex-start"
      look="outline"
      disabled={!worker}
      icon={ArrowUpRight}
      color="$textMuted"
      aria-label={t`Open the session of ${name}`}
      onPress={() => {
        if (worker) onOpen(worker.id);
      }}
    >
      {t`Open its session`}
    </Button>
  );
}

export function OpenWorker({ managerId, ...worker }: OpenWorkerProps) {
  const { data: manager } = useSession(managerId);
  return manager?.projectId ? <OpenFound projectId={manager.projectId} {...worker} /> : null;
}
