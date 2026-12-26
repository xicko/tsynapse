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
      label: 'Page from the agent',
      panel: <PagePage sessionId={sessionId} pageId={page} />,
    };
  }
  if (terminal) {
    return {
      label: 'Terminal',
      panel: <TerminalBeside key={terminal} sessionId={sessionId} terminalId={terminal} />,
    };
  }
  return {
    label: 'Changes',
    panel: changes.isShown(sessionId) ? <ChangesPage sessionId={sessionId} /> : null,
  };
}

export function AgentBeside({ sessionId, children }: AgentBesideProps) {
  return <SidePanel {...useBeside(sessionId)}>{children}</SidePanel>;
}
