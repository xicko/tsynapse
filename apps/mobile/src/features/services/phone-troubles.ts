import type { ServiceState } from 'tsynapse-native';

import { clockTime } from '@/time/format-time';

import { allowAccess, allowBattery, allowMessages, type Repair, sendWaiting } from './repairs';

const longWait = 15 * 60_000;

export type PhoneTroubleKind = 'access' | 'waiting' | 'messages' | 'battery';

export type Trouble = {
  readonly kind: PhoneTroubleKind;
  readonly title: string;
  readonly reason: string;
  readonly action: string;
  readonly repair: Repair;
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
      repair: allowAccess,
    });
  }
  if (waiting > 0 && waitingSince !== null && now - waitingSince > longWait) {
    troubles.push({
      kind: 'waiting',
      title: `${waiting} ${waiting === 1 ? 'notification waits' : 'notifications wait'} since ${clockTime(waitingSince, now)}`,
      reason: 'The phone tries again by itself.',
      action: 'Send now',
      repair: sendWaiting,
    });
  }
  if (!state.notificationsAllowed) {
    troubles.push({
      kind: 'messages',
      title: 'Messages cannot appear on this phone',
      reason: 'Android does not let tsynapse show notifications.',
      action: 'Allow messages',
      repair: allowMessages,
    });
  }
  if (!state.batteryUnrestricted) {
    troubles.push({
      kind: 'battery',
      title: 'Android may stop tsynapse in the background',
      reason: 'Notifications arrive late while the phone sleeps.',
      action: 'Allow it',
      repair: allowBattery,
    });
  }
  return troubles;
}
