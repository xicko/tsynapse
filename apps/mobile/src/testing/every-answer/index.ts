import { agentAnswers } from './agents.ts';
import { alwaysAnswers, answersOfOneApproval } from './always.ts';
import type { EveryAnswer } from './answer-types.ts';
import { appTrialAnswers } from './app-trial.ts';
import { answersOfSaving, artifactAnswers } from './artifacts.ts';
import { atWorkAnswers } from './at-work.ts';
import { batteryAnswers } from './battery.ts';
import { chatAnswers } from './chat.ts';
import { answersOfOneChat, chatsAnswers } from './chats.ts';
import { conversationAnswers } from './conversations.ts';
import { dayAnswers } from './days.ts';
import { answersOfOneDevice, deviceAnswers } from './devices.ts';
import { answersOfPlaces, explorerAnswers } from './explorer.ts';
import { fileAnswers } from './files.ts';
import { answersOfGuards } from './guards.ts';
import { hubAnswers } from './hub.ts';
import { leftoverAnswers } from './leftovers.ts';
import { answersOfLogin } from './login.ts';
import { lookoutAnswers } from './lookout.ts';
import { messageAnswers } from './messages.ts';
import { mockLocationAnswers } from './mock-location.ts';
import { newestAnswers } from './newest.ts';
import { notBackAnswers } from './not-back.ts';
import { oneAgentAnswers } from './one-agent.ts';
import { answersOfOverload, overloadIds } from './overload.ts';
import { programAnswers } from './programs.ts';
import { pullAnswers } from './pulls.ts';
import { ruleAnswers } from './rules.ts';
import { takeBackAnswers } from './take-back.ts';
import { templateAnswers } from './templates.ts';

export { ids, now } from './basics.ts';
export { overloadIds };
export const answersOfOne: Readonly<Record<string, unknown>> = {
  ...answersOfOneApproval,
  ...answersOfOneChat,
  ...answersOfOneDevice,
  ...answersOfSaving,
  ...answersOfLogin,
  ...answersOfGuards,
  ...answersOfPlaces,
  ...answersOfOverload,
};

export const everyAnswer: EveryAnswer = {
  ...agentAnswers,
  ...templateAnswers,
  ...alwaysAnswers,
  ...appTrialAnswers,
  ...artifactAnswers,
  ...atWorkAnswers,
  ...batteryAnswers,
  ...chatAnswers,
  ...chatsAnswers,
  ...conversationAnswers,
  ...dayAnswers,
  ...deviceAnswers,
  ...explorerAnswers,
  ...fileAnswers,
  ...hubAnswers,
  ...leftoverAnswers,
  ...lookoutAnswers,
  ...messageAnswers,
  ...mockLocationAnswers,
  ...newestAnswers,
  ...notBackAnswers,
  ...oneAgentAnswers,
  ...programAnswers,
  ...pullAnswers,
  ...ruleAnswers,
  ...takeBackAnswers,
};
