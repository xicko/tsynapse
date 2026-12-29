import { t } from '@lingui/core/macro';
import type { AgentPrompt, AgentTarget } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';
import { router } from 'expo-router';

import { openLater } from '@/features/later/open-later';

type LaterStart = {
  readonly agent: AgentPrompt;
  readonly targets: readonly AgentTarget[];
  readonly hasFiles: boolean;
  readonly asManager: boolean;
  readonly hasAllowance: boolean;
  readonly onPlanned: () => void;
};

function problemOf({ targets, hasFiles, asManager, hasAllowance }: LaterStart) {
  if (hasFiles) {
    return {
      title: t`Pictures and files cannot wait`,
      message: t`Remove them first. A prompt for later is only text.`,
    };
  }
  if (asManager) {
    return {
      title: t`A manager starts now`,
      message: t`Turn off "Make it the manager" for a start later.`,
    };
  }
  if (hasAllowance) {
    return {
      title: t`An allowance cannot wait`,
      message: t`Choose "No limit" for a start later, and set the allowance when it runs.`,
    };
  }
  if (targets.length === 1) return undefined;
  return {
    title: targets.length === 0 ? t`Pick a computer and a folder` : t`Pick only one folder`,
    message: t`A prompt for later starts one agent.`,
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
      showToast({ title: t`Pick a computer and a folder`, ...problem, tone: 'error' });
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
