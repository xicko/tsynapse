import { t } from '@lingui/core/macro';
import type { AgentSkill, AgentSkillList } from '@tsynapse/api';

import type { ShownSkills } from './skill-queries';

type Words = { readonly title: string; readonly message: string };

const reasons: Readonly<Record<NonNullable<AgentSkill['leftOut']>, string>> = {
  unreadable: t`Its SKILL.md cannot be read.`,
  name: t`Codex takes only names of at most 64 characters, without a slash.`,
  no_description: t`No description, so Codex does not know when to use it.`,
  owner_only: t`Only you may call it. Codex would call it by itself.`,
  nested: t`It holds more skills inside.`,
  taken: t`Codex has another skill with this name.`,
};

export function reasonOf({ leftOut }: AgentSkill): string {
  return (leftOut && reasons[leftOut]) ?? t`Codex cannot use it.`;
}

export function obstacleWords(
  obstacle: NonNullable<AgentSkillList['obstacle']>,
  computer: string,
): Words {
  switch (obstacle) {
    case 'no_codex':
      return {
        title: t`${computer} has no Codex`,
        message: t`Claude Code finds your skills by itself.`,
      };
    case 'old_codex':
      return {
        title: t`Codex on ${computer} needs an update`,
        message: t`Until then it works without your skills.`,
      };
    case 'unreadable':
      return {
        title: t`The skills on ${computer} cannot be read`,
        message: t`Look at the folder .claude/skills there.`,
      };
  }
}

const roughly = (tokens: number) =>
  (tokens < 100 ? tokens : Math.round(tokens / 100) * 100).toLocaleString('en');

export function countWords({ items }: ShownSkills): string {
  const possible = items.filter(({ leftOut }) => !leftOut);
  const on = possible.filter(({ enabled }) => enabled).length;
  return t`${on.toLocaleString('en')} of ${possible.length.toLocaleString('en')} skills are on`;
}

export function roomWords({ items, room }: ShownSkills): string {
  const taken = items.reduce((sum, { enabled, tokens }) => sum + (enabled ? tokens : 0), 0);
  if (taken === 0) return t`Codex gets none of your skills.`;
  if (!room) return t`Their list takes about ${roughly(taken)} tokens of every conversation.`;
  if (taken <= room) {
    return t`Their list takes about ${roughly(taken)} of the ${roughly(room)} tokens that Codex keeps for it.`;
  }
  return t`Their list needs about ${roughly(taken)} tokens, but Codex keeps ${roughly(room)}. It may leave out some skills.`;
}
