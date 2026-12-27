import type { AgentSession, AgentTarget } from '@tsynapse/api';

import { effortsFor, fittingEffort } from '../efforts';

import type { StartOption } from './start-options';

export const targetLimit = 20;

export type ComputerChoice = {
  readonly provider: string;
  readonly directories: readonly string[];
  readonly model: string;
  readonly effort?: string;
  readonly branches?: Readonly<Record<string, string>>;
};

export type Choices = Readonly<Record<string, ComputerChoice>>;

export type FolderTarget = AgentTarget & { readonly directory: string };

type Started = Pick<
  AgentSession,
  'nodeId' | 'provider' | 'directory' | 'model' | 'effort' | 'worktree'
>;

export function firstChoice({ agents }: StartOption): ComputerChoice {
  const agent = agents.find(({ problem }) => !problem) ?? agents[0];
  const [directory] = agent?.directories ?? [];
  return {
    provider: agent?.name ?? '',
    directories: agent?.directories.length === 1 && directory ? [directory] : [],
    model: '',
  };
}

export type FolderOn = {
  readonly nodeId: string;
  readonly directory: string;
  readonly branch?: string | undefined;
};

export function choiceIn(
  { nodeId, directory, branch }: FolderOn,
  remembered: Choices,
  options: readonly StartOption[],
): Choices {
  const option = options.find(({ node }) => node.id === nodeId);
  if (!option) return {};
  const { branches: _, ...last } =
    stillPossible(remembered, options)[nodeId] ?? firstChoice(option);
  return { [nodeId]: withBranch({ ...last, directories: [directory] }, directory, branch) };
}

export function choicesOf(sessions: readonly Started[]): Choices {
  const choices: Record<string, ComputerChoice> = {};
  for (const { nodeId, provider, directory, model = '', effort, worktree } of sessions) {
    const before = choices[nodeId];
    const branches = worktree
      ? { ...before?.branches, [directory]: worktree.from }
      : before?.branches;
    choices[nodeId] = {
      provider,
      model,
      directories: [...(before?.directories ?? []), directory],
      ...(effort ? { effort } : {}),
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

export function stillPossible(
  choices: Choices,
  options: readonly StartOption[],
  awaited: readonly string[] = [],
): Choices {
  return Object.fromEntries(
    Object.entries(choices).flatMap(([nodeId, choice]) => {
      const option = options.find(({ node }) => node.id === nodeId);
      const agent = option?.agents.find(({ name }) => name === choice.provider);
      if (!agent) {
        return option?.sleeps || awaited.includes(nodeId) ? [[nodeId, choice] as const] : [];
      }
      const efforts = effortsFor(agent, choice.model);
      const effort = efforts.length > 0 ? fittingEffort(choice.effort ?? '', efforts) : '';
      return [[nodeId, { ...choice, effort }] as const];
    }),
  );
}

export function targetsOf(choices: Choices): FolderTarget[] {
  return Object.entries(choices).flatMap(
    ([nodeId, { provider, directories, model, effort, branches = {} }]) =>
      directories.map((directory) => ({
        nodeId,
        provider,
        directory,
        ...(model.trim() ? { model: model.trim() } : {}),
        ...(effort ? { effort } : {}),
        ...(branches[directory] ? { worktreeFrom: branches[directory] } : {}),
      })),
  );
}

export function withoutChoice(choices: Choices, removed: string): Choices {
  return Object.fromEntries(Object.entries(choices).filter(([nodeId]) => nodeId !== removed));
}
