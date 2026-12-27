import { agentAnswers } from './agents.ts';
import type { EveryAnswer } from './answer-types.ts';
import { artifactAnswers } from './artifacts.ts';
import { batteryAnswers } from './battery.ts';
import { chatAnswers } from './chat.ts';
import { conversationAnswers } from './conversations.ts';
import { dayAnswers } from './days.ts';
import { answersOfOneDevice, deviceAnswers } from './devices.ts';
import { fileAnswers } from './files.ts';
import { hubAnswers } from './hub.ts';
import { leftoverAnswers } from './leftovers.ts';
import { messageAnswers } from './messages.ts';
import { newestAnswers } from './newest.ts';
import { notBackAnswers } from './not-back.ts';
import { oneAgentAnswers } from './one-agent.ts';
import { pullAnswers } from './pulls.ts';
import { programAnswers } from './programs.ts';
import { ruleAnswers } from './rules.ts';
import { takeBackAnswers } from './take-back.ts';

export { ids, now } from './basics.ts';
export const answersOfOne: Readonly<Record<string, unknown>> = answersOfOneDevice;

export const everyAnswer: EveryAnswer = {
  ...agentAnswers,
  ...artifactAnswers,
  ...batteryAnswers,
  ...chatAnswers,
  ...conversationAnswers,
  ...dayAnswers,
  ...deviceAnswers,
  ...fileAnswers,
  ...hubAnswers,
  ...leftoverAnswers,
  ...messageAnswers,
  ...newestAnswers,
  ...notBackAnswers,
  ...oneAgentAnswers,
  ...pullAnswers,
  ...programAnswers,
  ...ruleAnswers,
  ...takeBackAnswers,
};
