import { t } from '@lingui/core/macro';
import { Card } from '@tsynapse/ui';
import { useMemo, type ReactNode } from 'react';

import { useProjects } from '../projects/project-queries';
import { inThousands } from '../steering/room';

import { linesOfProject, linesOfProjects } from './day-lines';
import { useTokenDays } from './day-queries';
import { DaysChart } from './days-chart';
import { DaysFold } from './days-fold';

const look = {
  label: t`Tokens of each day`,
  empty: t`No agent used tokens in the last 7 days.`,
  format: inThousands,
} as const;

export function TokenDays({ children }: { readonly children: ReactNode }) {
  return (
    <Card py="$2">
      <DaysFold head={t`Tokens of the last 7 days`}>{children}</DaysFold>
    </Card>
  );
}

export function TokenDaysOfAll() {
  const query = useTokenDays();
  const projects = useProjects();
  const known = projects.data;
  const { data } = query;
  const lines = useMemo(() => data && linesOfProjects(data, known ?? []), [data, known]);
  return <DaysChart {...look} lines={lines} query={query} />;
}

export function TokenDaysOfProject({ projectId }: { readonly projectId: string }) {
  const query = useTokenDays();
  const { data } = query;
  const lines = useMemo(() => data && linesOfProject(data, projectId), [data, projectId]);
  return <DaysChart {...look} lines={lines} query={query} />;
}
