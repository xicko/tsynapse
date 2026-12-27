import type { AnswerResult } from '@tsynapse/api';

type Outcome = Exclude<AnswerResult['outcome'], 'done'>;

type Words = { readonly title: string; readonly message: string };

const messages: Readonly<Record<Outcome, (deviceName: string) => string>> = {
  gone: (deviceName) =>
    `${deviceName} does not show this notification any more. Open the app there.`,
  changed: (deviceName) =>
    `${deviceName} shows something else in its place now. Look at the newest message.`,
  off: (deviceName) =>
    `${deviceName} takes no answers from other devices. Turn it on there, under Background services.`,
  failed: (deviceName) => `${deviceName} could not pass it on to the app.`,
  unreachable: (deviceName) =>
    `${deviceName} did not fetch it in 20 seconds. See if it is on and has a network.`,
  unknown: (deviceName) =>
    `${deviceName} got it, but did not say how it ended. Look into the chat before you send it again.`,
};

export function wordsFor(outcome: Outcome, deviceName = 'The phone'): Words {
  return {
    title: outcome === 'unknown' ? 'Not confirmed' : 'Nothing was sent',
    message: messages[outcome](deviceName),
  };
}
