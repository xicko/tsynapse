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

function changed(request, change) {
  const answer = good(request);
  return { ...answer, body: JSON.stringify(change(JSON.parse(answer.body))) };
}

export const helpersAreDone = only('/agent-sessions/{sessionId}', (request) =>
  changed(request, (session) => ({ ...session, helpers: 0 })),
);

export const jobsAreDone = only('/explorer/jobs', (request) =>
  changed({ ...request, search: undefined }, ({ items }) => ({
    items: items.filter(({ canUndo }) => canUndo),
  })),
);
