import type { BackgroundServices, ServiceState } from 'tsynapse-native';

import { formatMoment } from '@/features/notifications/sender-text';

const longWait = 15 * 60_000;

export type PhoneTroubleKind = 'access' | 'waiting' | 'messages' | 'battery';

export type Trouble = {
  readonly kind: PhoneTroubleKind;
  readonly title: string;
  readonly reason: string;
  readonly action: string;
  readonly repair: (services: BackgroundServices) => boolean | Promise<void> | undefined;
};

export function troublesOf(state: ServiceState, now: number): readonly Trouble[] {
  const { waitingNotifications: waiting, waitingSince } = state;
  const troubles: Trouble[] = [];
  if (!state.mirrorAllowed) {
    troubles.push({
      kind: 'access',
      title: 'This phone does not send its notifications',
      reason: 'Android does not let tsynapse read them.',
      action: 'Allow access',
      repair: (services) => services.openMirrorSettings(),
    });
  }
  if (waiting > 0 && waitingSince !== null && now - waitingSince > longWait) {
    troubles.push({
      kind: 'waiting',
      title: `${waiting} ${waiting === 1 ? 'notification waits' : 'notifications wait'} since ${formatMoment(waitingSince, now)}`,
      reason: 'The phone tries again by itself.',
      action: 'Send now',
      repair: (services) => {
        services.sendWaiting();
        return undefined;
      },
    });
  }
  if (!state.notificationsAllowed) {
    troubles.push({
      kind: 'messages',
      title: 'Messages cannot appear on this phone',
      reason: 'Android does not let tsynapse show notifications.',
      action: 'Allow messages',
      repair: (services) => services.allowNotifications(),
    });
  }
  if (!state.batteryUnrestricted) {
    troubles.push({
      kind: 'battery',
      title: 'Android may stop tsynapse in the background',
      reason: 'Notifications arrive late while the phone sleeps.',
      action: 'Allow it',
      repair: (services) => services.askForUnrestrictedBattery(),
    });
  }
  return troubles;
}
