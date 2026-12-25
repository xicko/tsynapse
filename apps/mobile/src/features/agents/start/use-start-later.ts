import type { AgentPrompt, AgentTarget } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';
import { router } from 'expo-router';

import { openLater } from '@/features/later/open-later';

type LaterStart = {
  readonly agent: AgentPrompt;
  readonly targets: readonly AgentTarget[];
  readonly hasFiles: boolean;
  readonly asManager: boolean;
  readonly onPlanned: () => void;
};

function problemOf({ targets, hasFiles, asManager }: LaterStart) {
  if (hasFiles) {
    return {
      title: 'Pictures and files cannot wait',
      message: 'Remove them first. A prompt for later is only text.',
    };
  }
  if (asManager) {
    return {
      title: 'A manager starts now',
      message:
        'Turn off "Make it the manager" for a start later. You can choose it in its menu then.',
    };
  }
  if (targets.length === 1) return undefined;
  return {
    title: targets.length === 0 ? 'Pick a computer and a folder' : 'Pick only one folder',
    message: 'A prompt for later starts one agent.',
  };
}

function leave(): void {
  if (router.canGoBack()) router.back();
  else router.replace('/agents');
}

export function useStartLater(start: LaterStart): () => void {
  return () => {
    const problem = problemOf(start);
    const [target] = start.targets;
    if (problem || !target) {
      showToast({ title: 'Pick a computer and a folder', ...problem, tone: 'error' });
      return;
    }
    openLater({
      kind: 'start',
      agent: { ...start.agent, ...target },
      onPlanned: () => {
        start.onPlanned();
        leave();
      },
    });
  };
}
