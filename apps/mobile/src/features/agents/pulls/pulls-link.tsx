import { t } from '@lingui/core/macro';
import type { AgentProject } from '@tsynapse/api';
import { Group, Row } from '@tsynapse/ui';

import { useTellMissing } from '@/queries/missing-parts';

import { whoIsOlder } from '../changes/change-queries';
import { openPulls } from '../open-agent';
import { useComputers } from '../use-computers';

import { useOpenPulls } from './pull-queries';
import { isOnGitHub, obstacleTold, openText } from './pull-words';

export function PullsLink({ project }: { readonly project: AgentProject }) {
  const isThere = isOnGitHub(project.repository);
  const query = useOpenPulls(project.id, { enabled: isThere });
  const { nameOf } = useComputers();
  const isOlder = whoIsOlder(query.error) !== undefined;
  useTellMissing(query, t`pull requests`, isThere && !isOlder);
  if (!isThere || isOlder) return null;
  const { data } = query;
  const about = () => {
    if (!data) return query.isError ? t`Not known now` : '…';
    if (data.obstacle) return obstacleTold(data.obstacle, nameOf(data.nodeId ?? '')).title;
    return openText(data);
  };
  return (
    <Group>
      <Row
        icon="pullRequest"
        title={t`Pull requests`}
        detail={about()}
        onPress={() => openPulls(project.id)}
      />
    </Group>
  );
}
