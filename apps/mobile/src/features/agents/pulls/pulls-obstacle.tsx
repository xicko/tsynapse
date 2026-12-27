import { t } from '@lingui/core/macro';
import { Button, EmptyState } from '@tsynapse/ui';

import { WakeOffer } from '@/features/files/wake-offer';
import { useManualRefresh } from '@/queries/use-manual-refresh';

import { useProject } from '../projects/project-queries';
import { GitHubHelp } from '../publish/git-hub-help';
import { useComputers } from '../use-computers';

import { obstacleTold, type Obstacle } from './pull-words';

type PullsObstacleProps = {
  readonly projectId: string;
  readonly obstacle: Obstacle;
  readonly nodeId: string | undefined;
  readonly look: () => Promise<unknown>;
};

export function PullsObstacle({ projectId, obstacle, nodeId = '', look }: PullsObstacleProps) {
  const { refreshing, refresh } = useManualRefresh(look);
  const { data: project } = useProject(projectId);
  const { get, nameOf } = useComputers();
  const { title, message = '', help } = obstacleTold(obstacle, nameOf(nodeId));
  const away = project?.computers[0]?.nodeId;
  return (
    <EmptyState title={title} message={message}>
      {help ? <GitHubHelp help={help} nodeId={nodeId} centered /> : null}
      {obstacle === 'no_computer' && away ? (
        <WakeOffer computer={get(away)} inGap="$4" then={t`Then the pull requests show up here.`} />
      ) : null}
      <Button look="outline" busy={refreshing} onPress={refresh}>
        {t`Look again`}
      </Button>
    </EmptyState>
  );
}
