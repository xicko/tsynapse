import { t } from '@lingui/core/macro';
import { Swap } from '@tsynapse/ui';
import type { ReactNode } from 'react';

import { useShownItem } from '@/navigation/details/shown-item';
import { SidePanel } from '@/navigation/side-panel/side-panel';

import { ChangesPage } from '../changes/changes-screen';
import { PagePage } from '../pages/page-screen';

import { TerminalBeside } from './terminal-beside';

type AgentBesideProps = { readonly sessionId: string; readonly children: ReactNode };

function useBeside(sessionId: string) {
  const page = useShownItem('page').shown;
  const terminal = useShownItem('terminal').shown;
  const changes = useShownItem('changes');
  if (page) {
    return {
      label: t`Page from the agent`,
      kind: 'page',
      content: <PagePage sessionId={sessionId} pageId={page} />,
    };
  }
  if (terminal) {
    return {
      label: t`Terminal`,
      kind: terminal,
      content: <TerminalBeside sessionId={sessionId} terminalId={terminal} />,
    };
  }
  if (!changes.isShown(sessionId)) return undefined;
  return { label: t`Changes`, kind: 'changes', content: <ChangesPage sessionId={sessionId} /> };
}

export function AgentBeside({ sessionId, children }: AgentBesideProps) {
  const beside = useBeside(sessionId);
  return (
    <SidePanel
      label={beside?.label ?? t`Beside the conversation`}
      panel={
        beside ? (
          <Swap quick at={beside.kind} style={{ flex: 1 }}>
            {beside.content}
          </Swap>
        ) : null
      }
    >
      {children}
    </SidePanel>
  );
}
