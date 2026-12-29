import { t } from '@lingui/core/macro';
import type { AgentRewind, AgentTakeBack } from '@tsynapse/api';

import { whyItStays } from '../take-back/take-back-text';

type Told = { readonly title: string; readonly message: string };

const told: Readonly<Record<NonNullable<AgentRewind['obstacle']>, Told>> = {
  at_work: {
    title: t`The agent works`,
    message: t`It or something that it started still runs. Wait until that has ended, or stop it.`,
  },
  no_folder: {
    title: t`The worktree was removed`,
    message: t`Without it the session cannot continue.`,
  },
  unknown: {
    title: t`This message cannot be found`,
    message: t`Its place in the conversation of the agent is not known.`,
  },
  gone: {
    title: t`The agent no longer has this message`,
    message: t`Its conversation on the computer was deleted or began again.`,
  },
  shortened: {
    title: t`The agent has shortened its conversation`,
    message: t`It only knows a summary of this message. Choose a later one.`,
  },
  open_elsewhere: {
    title: t`The conversation is open elsewhere`,
    message: t`Close it on the computer, for example in a terminal, and try again.`,
  },
  older_program: {
    title: t`The agent needs an update`,
    message: t`Update it on the computer and try again.`,
  },
  only_part: {
    title: t`The agent did not get all the way back`,
    message: t`What it forgot is folded away. Close this and try again.`,
  },
};

export const whyNotBack = (obstacle: NonNullable<AgentRewind['obstacle']>): Told => told[obstacle];

export function whyFilesStay(files: AgentTakeBack | undefined): string | undefined {
  if (!files) return t`The computer did not compare them.`;
  return files.obstacle && whyItStays(files.obstacle).title;
}
