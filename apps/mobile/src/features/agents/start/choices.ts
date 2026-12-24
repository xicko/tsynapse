import type { AgentSession, AgentTarget } from '@tsynapse/api';

import type { StartOption } from './start-options';

export const targetLimit = 20;

export type ComputerChoice = {
  readonly provider: string;
  readonly directories: readonly string[];
  readonly model: string;
  readonly branches?: Readonly<Record<string, string>>;
};

export type Choices = Readonly<Record<string, ComputerChoice>>;

type Started = Pick<AgentSession, 'nodeId' | 'provider' | 'directory' | 'model' | 'worktree'>;

export function firstChoice({ agents }: StartOption): ComputerChoice {
  const agent = agents.find(({ problem }) => !problem) ?? agents[0];
  const [directory] = agent?.directories ?? [];
  return {
    provider: agent?.name ?? '',
    directories: agent?.directories.length === 1 && directory ? [directory] : [],
    model: '',
  };
}

export function choicesOf(sessions: readonly Started[]): Choices {
  const choices: Record<string, ComputerChoice> = {};
  for (const { nodeId, provider, directory, model = '', worktree } of sessions) {
    const before = choices[nodeId];
    const branches = worktree
      ? { ...before?.branches, [directory]: worktree.from }
      : before?.branches;
    choices[nodeId] = {
      provider,
      model,
      directories: [...(before?.directories ?? []), directory],
      ...(branches ? { branches } : {}),
    };
  }
  return choices;
}

export function withBranch(
  { branches = {}, ...choice }: ComputerChoice,
  directory: string,
  branch: string | undefined,
): ComputerChoice {
  const others = Object.entries(branches).filter(([other]) => other !== directory);
  const own = branch === undefined ? [] : [[directory, branch] as const];
  return { ...choice, branches: Object.fromEntries([...others, ...own]) };
}

export function stillPossible(choices: Choices, options: readonly StartOption[]): Choices {
  return Object.fromEntries(
    Object.entries(choices).filter(([nodeId, { provider }]) =>
      options.some(
        ({ node, agents }) => node.id === nodeId && agents.some(({ name }) => name === provider),
      ),
    ),
  );
}

export function targetsOf(choices: Choices): AgentTarget[] {
  return Object.entries(choices).flatMap(
    ([nodeId, { provider, directories, model, branches = {} }]) =>
      directories.map((directory) => ({
        nodeId,
        provider,
        directory,
        ...(model.trim() ? { model: model.trim() } : {}),
        ...(branches[directory] ? { worktreeFrom: branches[directory] } : {}),
      })),
  );
}

export function withoutChoice(choices: Choices, removed: string): Choices {
  return Object.fromEntries(Object.entries(choices).filter(([nodeId]) => nodeId !== removed));
}
