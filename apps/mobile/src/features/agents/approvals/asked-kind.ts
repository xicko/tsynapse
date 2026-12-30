import { plural, t } from '@lingui/core/macro';
import type { AgentApproval } from '@tsynapse/api';

type Kind = NonNullable<AgentApproval['kind']>;

const askedTools = ['question', 'plan'] as const satisfies readonly Kind[];

export function kindOf({ kind, questions = [] }: AgentApproval): Kind {
  if (kind === 'plan') return 'plan';
  return kind === 'question' && questions.length > 0 ? 'question' : 'permission';
}

export function isAskedTool(tool: string | undefined): boolean {
  return askedTools.some((asked) => asked === tool);
}

export function whatWaits(approval: AgentApproval): string {
  const { tool, questions = [], worker } = approval;
  switch (kindOf(approval)) {
    case 'question':
      return plural(Math.max(questions.length, 1), {
        one: 'A question',
        other: '# questions',
      });
    case 'plan':
      return t`A plan`;
    case 'permission':
      return worker ? t`Start a worker on another computer` : tool;
  }
}

const fileFirst = /^file_path: (.+)(?:\n[^]*)?$/;
const commandFirst = /^command: /;

function inShort(summary: string): string {
  const path = fileFirst.exec(summary)?.[1];
  return path ? path.split(/[\\/]/).slice(-2).join('/') : summary.replace(commandFirst, '');
}

export function previewOf(approval: AgentApproval): string {
  const { summary, questions = [] } = approval;
  switch (kindOf(approval)) {
    case 'question':
      return questions.map(({ text }) => text).join('\n');
    case 'plan':
      return summary.replace(/^#+\s+/gm, '').replace(/\n{2,}/g, '\n');
    case 'permission':
      return inShort(summary);
  }
}
