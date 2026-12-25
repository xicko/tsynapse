import type { AgentSkill, AgentSkillList } from '@tsynapse/api';

import type { ShownSkills } from './skill-queries';

type Words = { readonly title: string; readonly message: string };

const reasons: Readonly<Record<NonNullable<AgentSkill['leftOut']>, string>> = {
  unreadable: 'Its SKILL.md cannot be read.',
  name: 'Codex takes no such name. It needs at most 64 characters, without a slash.',
  no_description: 'It has no description, so Codex could not tell when to use it.',
  owner_only: 'Only you may call it, and Codex would call it by itself.',
  nested: 'It holds more skills inside, and Codex would list each of them.',
  taken: 'Codex has another skill with this name.',
};

export function reasonOf({ leftOut }: AgentSkill): string {
  return (leftOut && reasons[leftOut]) ?? 'Codex cannot use it.';
}

export function obstacleWords(
  obstacle: NonNullable<AgentSkillList['obstacle']>,
  computer: string,
): Words {
  switch (obstacle) {
    case 'no_codex':
      return {
        title: `${computer} has no Codex`,
        message: 'Claude Code finds your skills by itself, so there is nothing to choose here.',
      };
    case 'old_codex':
      return {
        title: `Codex on ${computer} needs an update`,
        message: 'Its version takes no skills from tsynapse. Its sessions work without them.',
      };
    case 'unreadable':
      return {
        title: `The skills on ${computer} cannot be read`,
        message: 'Look at the folder .claude/skills there. Codex works without them until then.',
      };
  }
}

const roughly = (tokens: number) =>
  (tokens < 100 ? tokens : Math.round(tokens / 100) * 100).toLocaleString('en');

export function countWords({ items }: ShownSkills): string {
  const possible = items.filter(({ leftOut }) => !leftOut);
  const on = possible.filter(({ enabled }) => enabled).length;
  return `${on.toLocaleString('en')} of ${possible.length.toLocaleString('en')} skills are on`;
}

export function roomWords({ items, room }: ShownSkills): string {
  const taken = items.reduce((sum, { enabled, tokens }) => sum + (enabled ? tokens : 0), 0);
  if (taken === 0) return 'Codex gets none of your skills.';
  if (!room) return `Their list takes about ${roughly(taken)} tokens of every conversation.`;
  if (taken <= room) {
    return `Their list takes about ${roughly(taken)} of the ${roughly(room)} tokens that Codex keeps for it.`;
  }
  return `Their list needs about ${roughly(taken)} tokens, and Codex keeps ${roughly(room)} for it. So Codex shortens the descriptions, and may leave out some skills.`;
}
