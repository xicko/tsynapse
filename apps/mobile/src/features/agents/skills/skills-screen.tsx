import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';
import { EmptyState, SearchField } from '@tsynapse/ui';
import { useState } from 'react';
import { XStack } from 'tamagui';

import { NeedsUpdate } from '@/components/needs-update';
import { PageColumn, pageEdge } from '@/components/page-column';
import { QueryView } from '@/queries/query-view';

import { whoIsOlder } from '../changes/change-queries';
import { PageOfComputer } from '../computers/page-of-computer';
import { useProviders } from '../use-providers';

import { SkillList } from './skill-list';
import { useSkills } from './skill-queries';
import { obstacleWords } from './skill-words';
import { SkillsPageShape, SkillsShape } from './skills-shape';

const providersLast = 5 * 60_000;

function SkillsOfComputer({ node }: { readonly node: Node }) {
  const [typed, setTyped] = useState('');
  const query = useSkills(node.id);
  const { displayName: computer } = node;
  const older = whoIsOlder(query.error);

  if (older) {
    return <NeedsUpdate computer={older === 'hub' ? undefined : computer} />;
  }
  return (
    <QueryView
      query={query}
      loading={t`Reading your skills…`}
      shape={<SkillsShape />}
      failed={t`Could not read your skills`}
    >
      {(skills) => {
        if (skills.obstacle) return <EmptyState {...obstacleWords(skills.obstacle, computer)} />;
        if (skills.items.length === 0) {
          return (
            <EmptyState
              title={t`No skills on ${computer}`}
              message={t`Skills in the folder .claude/skills of this computer appear here.`}
            />
          );
        }
        return (
          <>
            <PageColumn kind="text" pb={pageEdge}>
              <XStack>
                <SearchField label={t`Search skills`} value={typed} onChange={setTyped} />
              </XStack>
            </PageColumn>
            <SkillList
              nodeId={node.id}
              skills={skills}
              search={typed.trim()}
              refetch={query.refetch}
            />
          </>
        );
      }}
    </QueryView>
  );
}

export function SkillsScreen() {
  const { data, isFetched } = useProviders(providersLast);
  const withCodex = new Set(
    data?.items.flatMap(({ name, nodeId }) => (name === 'codex' ? [nodeId] : [])),
  );
  return (
    <PageOfComputer
      isReady={isFetched}
      isBest={({ id }) => withCodex.has(id)}
      shape={<SkillsPageShape />}
      words={{
        none: t`The skills of Claude Code and Codex on your computers appear here.`,
        away: t`Its skills appear here when it is on again. What you chose is kept.`,
        then: t`Then its skills show up here.`,
      }}
    >
      {(node) => <SkillsOfComputer node={node} />}
    </PageOfComputer>
  );
}
