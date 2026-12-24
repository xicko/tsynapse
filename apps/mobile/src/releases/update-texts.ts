import type { AppUpdateState } from 'tsynapse-native';

type Tone = '$textMuted' | '$warningText' | '$dangerText';

const oneSecond = 1_000;
const worthTelling = 15 * oneSecond;
const oneMinute = 60 * oneSecond;

export function lastTime(tookMillis: number | null | undefined): string {
  if (!tookMillis || tookMillis < worthTelling) return '';
  const minutes = Math.round(tookMillis / oneMinute);
  const long =
    tookMillis < 1.5 * oneMinute
      ? `${Math.round(tookMillis / oneSecond)} seconds`
      : `${minutes} minutes`;
  return ` Last time this took ${long}.`;
}

export const whileAndroidInstalls = (tookMillis: number | null | undefined) =>
  `Android checks and installs it. Google Play Protect may need a minute or two, because it has never seen this version. You can go on using the app until it closes.${lastTime(tookMillis)}`;

export type UpdateText = {
  readonly text: string;
  readonly tone: Tone;
  readonly canPress: boolean;
};

export const howToMove =
  'To move once: take what you need out of this app, uninstall it, open the hub in the browser of this phone, and get the Android app under Settings. After that it updates by itself.';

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

function percent({ doneBytes, sizeBytes }: AppUpdateState): string {
  return sizeBytes ? `, ${Math.floor((doneBytes / sizeBytes) * 100)}%` : '';
}

export function updateText(state: AppUpdateState): UpdateText | undefined {
  const next = `Version ${state.release ?? 'of the hub'}`;
  switch (state.step) {
    case 'unknown':
    case 'not-offered':
      return undefined;
    case 'current':
      return quiet('This is the newest app that the hub has.');
    case 'hub-away':
      return quiet('The hub did not answer. The app looks again by itself.', true);
    case 'test-build':
      return warning(
        `This app was installed as a test build, so it cannot take the app of the hub. ${howToMove}`,
      );
    case 'other-key':
      return warning(
        `This app was signed with another key than the app of the hub, so it cannot take it. ${howToMove}`,
      );
    case 'switched-off':
      return quiet(`${next} is on the hub.`, true);
    case 'put-off':
      return quiet(`${next} waits, because you chose later. The app asks again tomorrow.`, true);
    case 'waits-for-wifi':
      return quiet(`${next} waits for Wi-Fi.`, true);
    case 'downloading':
      return quiet(`${next} is downloading${percent(state)}.`);
    case 'waits-for-rest':
      return quiet(
        `${next} is ready. It is installed when this app is not on the screen and has nothing to do.`,
        true,
      );
    case 'installing':
      return quiet(`${next} has arrived. ${whileAndroidInstalls(state.tookMillis)}`);
    case 'confirm':
      return warning(`${next} is ready. Android asks you before it installs it.`, true);
    case 'phone-full':
      return failure(`This phone has not enough free space for the new version.`);
    case 'damaged':
      return failure(`${next} arrived damaged. The app tries again within a day.`);
    case 'untrusted':
      return failure(
        'The hub sent an app that is not the next version of this one. It was thrown away.',
      );
    case 'refused':
      return failure(
        `Android did not install it${state.detail ? `: ${state.detail}` : ''}. The app tries again within a day.`,
      );
  }
}
