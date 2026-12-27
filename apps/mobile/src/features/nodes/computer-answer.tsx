import { t } from '@lingui/core/macro';
import type { ReactNode } from 'react';

import { isMissing } from '@/hub/is-missing';
import { hubTooOld } from '@/hub/needs-update';
import { useProblem } from '@/queries/use-problem';
import { sentence } from '@/sentences/sentence';

import { ComputerFrame, type AnsweringNode } from './computer-frame';
import { useTellAnswer } from './in-order-of-answers';

type Asked<Data> = {
  readonly data: Data | undefined;
  readonly error: unknown;
  readonly isFetching: boolean;
  readonly refetch: () => unknown;
};

type ComputerAnswerProps<Data> = {
  readonly node: AnsweringNode;
  readonly query: Asked<Data>;
  readonly countOf: (data: Data) => string;
  readonly noteOf: (data: Data) => string | undefined;
  readonly children: (data: Data) => ReactNode;
};

export function ComputerAnswer<Data>({
  node,
  query: { data, error, isFetching, refetch },
  countOf,
  noteOf,
  children,
}: ComputerAnswerProps<Data>) {
  const problem = useProblem(error);
  const isHeard = useTellAnswer(node.id, data !== undefined || problem !== undefined);
  const isOlderHub = isMissing(error);
  const said = isOlderHub ? hubTooOld : problem ? sentence(problem) : data && noteOf(data);
  const failed = isOlderHub ? t`Not searched` : t`No answer`;
  const status = problem ? failed : data && countOf(data);
  if (!isHeard) return null;
  return (
    <ComputerFrame
      node={node}
      stage={data ? 'answered' : problem ? 'failed' : 'asked'}
      isWaiting={isFetching}
      status={isFetching ? t`Searching…` : status}
      note={said}
      onAskAgain={problem && !isOlderHub && !isFetching ? () => void refetch() : undefined}
    >
      {data ? children(data) : null}
    </ComputerFrame>
  );
}
