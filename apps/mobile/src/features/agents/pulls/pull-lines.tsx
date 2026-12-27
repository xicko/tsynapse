import type { AgentOpenPullRequest } from '@tsynapse/api';
import { Problem } from '@tsynapse/ui';
import { Text } from 'tamagui';

import { shortTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { pullRequestProblem } from '../publish/branch-words';
import { revealHidden } from '../text/plain-text';
import { PlainText } from '../text/plain-text-view';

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
  const age = old && looking ? `${old}, asking again…` : old;
  return (
    <>
      <Text role="heading" fontSize="$5" fontWeight="600">
        {revealHidden(title)}
      </Text>
      {problem ? <Problem lasts>{problem}</Problem> : null}
      {standing ? <Text fontSize="$3">{standing}</Text> : null}
      <Text fontSize="$2" color="$textMuted">
        {[revealHidden(author ?? 'A deleted account'), shortTime(changedAt, now), age]
          .filter(Boolean)
          .join(' · ')}
      </Text>
      <PlainText code fontSize="$2" color="$textMuted">
        {`${fork ? 'a copy: ' : ''}${branch} → ${base}`}
      </PlainText>
    </>
  );
}
