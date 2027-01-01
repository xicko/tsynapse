import { plural, t } from '@lingui/core/macro';
import type { AppUpdateState } from 'tsynapse-native';

import { formatBytes } from '@/features/files/file-facts';

import type { Age } from './compare-releases';
import { minutesOnScreen } from './minutes-on-screen';

type Tone = '$textMuted' | '$warningText' | '$dangerText';

const oneSecond = 1_000;
const worthTelling = 15 * oneSecond;
const oneMinute = 60 * oneSecond;

function lastTime(tookMillis: number): string {
  if (tookMillis < 1.5 * oneMinute) {
    return plural(Math.round(tookMillis / oneSecond), {
      one: 'Last time this took # second.',
      other: 'Last time this took # seconds.',
    });
  }
  return plural(Math.round(tookMillis / oneMinute), {
    one: 'Last time this took # minute.',
    other: 'Last time this took # minutes.',
  });
}

type Took = number | null | undefined;

const isWorthTelling = (tookMillis: Took): tookMillis is number =>
  typeof tookMillis === 'number' && tookMillis >= worthTelling;

const withLastTime = (text: string, tookMillis: Took) =>
  isWorthTelling(tookMillis) ? `${text} ${lastTime(tookMillis)}` : text;

export const sizeAndTime = (sizeBytes: number | null | undefined, tookMillis: Took) =>
  [
    sizeBytes ? `${formatBytes(sizeBytes)}.` : '',
    isWorthTelling(tookMillis) ? lastTime(tookMillis) : '',
  ]
    .filter(Boolean)
    .join(' ');

export const whileAndroidInstalls = (tookMillis: Took) =>
  withLastTime(t`Android checks it for a minute or two. You can keep using the app.`, tookMillis);

export type UpdateText = {
  readonly text: string;
  readonly tone: Tone;
  readonly canPress: boolean;
};

const howToMove = t`To move once: save what you need, uninstall this app, and get the new one in your browser under Settings, This browser.`;

const quiet = (text: string, canPress = false): UpdateText => ({
  text,
  tone: '$textMuted',
  canPress,
});
const warning = (text: string, canPress = false): UpdateText => ({
  text,
  tone: '$warningText',
  canPress,
});
const failure = (text: string): UpdateText => ({ text, tone: '$dangerText', canPress: true });

function downloadText(release: string, { doneBytes, sizeBytes }: AppUpdateState): string {
  if (!sizeBytes) return t`Version ${release} is downloading.`;
  const percent = Math.floor((doneBytes / sizeBytes) * 100);
  return t`Version ${release} is downloading, ${percent}%.`;
}

function refusalText(detail: string | null): string {
  const said = detail ? t`Android did not install it: ${detail}.` : t`Android did not install it.`;
  return [said, t`The app tries again within a day.`].join(' ');
}

function trialText(release: string, { trial }: AppUpdateState): UpdateText {
  const first = trial?.triedBy ?? t`another phone`;
  if (trial?.state === 'failed') {
    return warning(
      t`Version ${release} fails on ${first}. This phone waits for a repaired one.`,
      true,
    );
  }
  if (trial?.state === 'silent') {
    return warning(
      t`Version ${release} went to ${first} first, and it has not connected since. This phone waits.`,
      true,
    );
  }
  if (!trial?.onScreenSeconds) {
    return quiet(t`Version ${release} goes to ${first} first. Then this phone follows.`, true);
  }
  const minutes = minutesOnScreen(trial);
  return quiet(
    t`Version ${release} has run on ${first} for ${minutes}. Then this phone follows.`,
    true,
  );
}

function currentText(age: Age): UpdateText | undefined {
  if (age === 'newer') return undefined;
  const isSame = age === 'same' || age === 'unknown';
  return quiet(isSame ? t`Up to date` : t`The hub has no newer app for this system.`);
}

export function updateText(state: AppUpdateState, age: Age): UpdateText | undefined {
  const release = state.release ?? '…';
  switch (state.step) {
    case 'unknown':
    case 'not-offered':
      return undefined;
    case 'current':
      return currentText(age);
    case 'hub-away':
      return quiet(t`The hub did not answer. The app looks again by itself.`, true);
    case 'test-build':
      return warning(t`This copy cannot update itself. ${howToMove}`);
    case 'other-key':
      return warning(
        t`The app of the hub has another key, so this one cannot take it. ${howToMove}`,
      );
    case 'switched-off':
      return quiet(t`Version ${release} is on the hub.`, true);
    case 'put-off':
      return quiet(t`Version ${release} waits until tomorrow, because you chose later.`, true);
    case 'waits-for-trial':
      return trialText(release, state);
    case 'waits-for-wifi':
      return quiet(t`Version ${release} waits for Wi-Fi.`, true);
    case 'downloading':
      return quiet(downloadText(release, state));
    case 'waits-for-rest':
      return quiet(
        t`Version ${release} is ready. It is installed when this app is not on the screen and has nothing to do.`,
        true,
      );
    case 'installing':
      return quiet(
        [t`Version ${release} has arrived.`, whileAndroidInstalls(state.tookMillis)].join(' '),
      );
    case 'confirm':
      return warning(t`Version ${release} is ready. Android asks you before it installs it.`, true);
    case 'phone-full':
      return failure(t`This phone has not enough free space for the new version.`);
    case 'damaged':
      return failure(t`Version ${release} arrived damaged. The app tries again within a day.`);
    case 'untrusted':
      return failure(
        t`The hub sent an app that is not the next version of this one. It was deleted.`,
      );
    case 'refused':
      return failure(refusalText(state.detail));
  }
}
