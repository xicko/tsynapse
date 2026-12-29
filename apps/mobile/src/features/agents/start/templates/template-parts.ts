import type { AgentTemplate, AgentTemplateTarget } from '@tsynapse/api';

import { withBranch, type Choices, type ComputerChoice } from '../choices';
import type { LastStart } from '../last-start-store';

export function choicesOfTemplate(targets: readonly AgentTemplateTarget[]): Choices {
  const choices: Record<string, ComputerChoice> = {};
  for (const { nodeId, provider, directory, model = '', effort, worktreeFrom } of targets) {
    const before = choices[nodeId];
    choices[nodeId] = withBranch(
      {
        ...before,
        provider,
        model,
        directories: [...(before?.directories ?? []), directory],
        ...(effort ? { effort } : {}),
      },
      directory,
      worktreeFrom,
    );
  }
  return choices;
}

export function settingsWith(
  { approvalPolicy: policy, planFirst = false, targets }: AgentTemplate,
  before: LastStart,
): LastStart {
  return {
    ...(policy ? { policy } : {}),
    planFirst,
    choices: targets.length > 0 ? choicesOfTemplate(targets) : before.choices,
  };
}

export function leftOut(
  template: AgentTemplate | undefined,
  wanted: Choices,
  possible: Choices,
): readonly AgentTemplateTarget[] {
  return (template?.targets ?? []).filter(({ nodeId }) => wanted[nodeId] && !possible[nodeId]);
}
