import type { AgentApproval } from '@tsynapse/api';

type Kind = NonNullable<AgentApproval['kind']>;

export const askedTools = ['question', 'plan'] as const satisfies readonly Kind[];

export function kindOf({ kind, questions = [] }: AgentApproval): Kind {
  if (kind === 'plan') return 'plan';
  return kind === 'question' && questions.length > 0 ? 'question' : 'permission';
}

export function isAskedTool(tool: string | undefined): boolean {
  return askedTools.some((asked) => asked === tool);
}

export function whatWaits(approval: AgentApproval): string {
  const { tool, questions = [] } = approval;
  switch (kindOf(approval)) {
    case 'question':
      return questions.length > 1 ? `${questions.length} questions` : 'A question';
    case 'plan':
      return 'A plan';
    case 'permission':
      return tool;
  }
}

export function previewOf(approval: AgentApproval): string {
  const { summary, questions = [] } = approval;
  return kindOf(approval) === 'question' ? questions.map(({ text }) => text).join('\n') : summary;
}
