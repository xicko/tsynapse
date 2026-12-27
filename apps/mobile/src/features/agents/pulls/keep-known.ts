import { t } from '@lingui/core/macro';
import { ApiError, type AgentPullRequestList } from '@tsynapse/api';

type Obstacle = NonNullable<AgentPullRequestList['obstacle']>;
type Answer = { readonly obstacle?: Obstacle | undefined };

const passing: Readonly<Partial<Record<Obstacle, string>>> = {
  unreachable: t`GitHub did not answer.`,
  slow: t`The computer did not answer in time.`,
  no_computer: t`No computer of this project is connected.`,
  older_computer: t`No connected computer could ask GitHub.`,
};

export const notAnswered = (detail: string): ApiError =>
  new ApiError(503, { type: 'about:blank', detail });

export function keepKnown<Fresh extends Answer>(fresh: Fresh, known: Answer | undefined): Fresh {
  const detail = fresh.obstacle && passing[fresh.obstacle];
  if (detail && known && !known.obstacle) throw notAnswered(detail);
  return fresh;
}
