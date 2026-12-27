import { t } from '@lingui/core/macro';
import type { AgentOpenPullRequest } from '@tsynapse/api';
import { Problem, Text } from '@tsynapse/ui';

import { revealHidden } from '@/components/plain-text';
import { PlainText } from '@/components/plain-text-view';
import { shortTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { pullRequestProblem } from '../publish/branch-words';

import { standingText } from './pull-words';

type PullLinesProps = {
  readonly pull: AgentOpenPullRequest & { readonly fork?: boolean | undefined };
  readonly old?: string | undefined;
  readonly looking?: boolean;
};

export function PullLines({ pull, old, looking = false }: PullLinesProps) {
  const now = useNow();
  const { title, author, branch, base, fork, changedAt } = pull;
  const problem = pullRequestProblem(pull);
  const standing = standingText(pull);
  const age = old && looking ? t`${old}, asking again…` : old;
  const from = fork ? t`a copy: ${branch}` : branch;
  return (
    <>
      <Text role="heading" fontSize="$5" fontWeight="600">
        {revealHidden(title)}
      </Text>
      {problem ? <Problem lasts>{problem}</Problem> : null}
      {standing ? <Text fontSize="$3">{standing}</Text> : null}
      <Text fontSize="$2" color="$textMuted">
        {[revealHidden(author ?? t`A deleted account`), shortTime(changedAt, now), age]
          .filter(Boolean)
          .join(' · ')}
      </Text>
      <PlainText code fontSize="$2" color="$textMuted">
        {`${from} → ${base}`}
      </PlainText>
    </>
  );
}
