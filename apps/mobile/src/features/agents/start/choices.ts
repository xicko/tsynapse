import type { AgentSession, AgentTarget } from '@tsynapse/api';

import type { StartOption } from './start-options';

export const targetLimit = 20;

export type ComputerChoice = {
  readonly provider: string;
  readonly directories: readonly string[];
  readonly model: string;
};

export type Choices = Readonly<Record<string, ComputerChoice>>;

type Started = Pick<AgentSession, 'nodeId' | 'provider' | 'directory' | 'model'>;

export function firstChoice({ agents }: StartOption): ComputerChoice {
  const [agent] = agents;
  const [directory] = agent?.directories ?? [];
  return {
    provider: agent?.name ?? '',
    directories: agent?.directories.length === 1 && directory ? [directory] : [],
    model: '',
  };
}

export function choicesOf(sessions: readonly Started[]): Choices {
  const choices: Record<string, ComputerChoice> = {};
  for (const { nodeId, provider, directory, model = '' } of sessions) {
    const directories = choices[nodeId]?.directories ?? [];
    choices[nodeId] = { provider, model, directories: [...directories, directory] };
  }
  return choices;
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

export function targetsOf(choices: Choices, options: readonly StartOption[]): AgentTarget[] {
  return Object.entries(stillPossible(choices, options)).flatMap(
    ([nodeId, { provider, directories, model }]) =>
      directories.map((directory) => ({
        nodeId,
        provider,
        directory,
        ...(model.trim() ? { model: model.trim() } : {}),
      })),
  );
}

export function withoutChoice(choices: Choices, removed: string): Choices {
  return Object.fromEntries(Object.entries(choices).filter(([nodeId]) => nodeId !== removed));
}
