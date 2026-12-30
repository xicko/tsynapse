import { setTimeout as sleep } from 'node:timers/promises';

import { emptyAnswer, fullAnswer, problem } from './answers.mjs';

export const good = fullAnswer;
export const empty = emptyAnswer;
export const never = () => new Promise(() => undefined);
export const unreachable = () => undefined;
export const failed = () => problem(500, 'The database did not answer.');
export const refused = () => problem(403, 'this account may not use the hub');

export const late =
  (waitOf, rule = good) =>
  async (request) => {
    await sleep(typeof waitOf === 'number' ? waitOf : waitOf(request));
    return rule(request);
  };

export const only = (templates, rule, others = good) => {
  const chosen = new Set([templates].flat());
  return (request) => (chosen.has(request.operation) ? rule(request) : others(request));
};

export const refusedByPhone = (kind) =>
  only('/devices/{deviceId}/adb/commands', () =>
    problem(502, 'The phone did not answer.', `urn:tsynapse:adb:${kind}`),
  );

export const helpersAreDone = only('/agent-sessions/{sessionId}', (request) => {
  const answer = good(request);
  return { ...answer, body: JSON.stringify({ ...JSON.parse(answer.body), helpers: 0 }) };
});
