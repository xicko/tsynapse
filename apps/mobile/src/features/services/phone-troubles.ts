import { plural, t } from '@lingui/core/macro';
import type { RootStep, ServiceState } from 'tsynapse-native';

import { clockTime } from '@/time/format-time';

import {
  allowAccess,
  allowBattery,
  allowMessages,
  askRootAgain,
  goOnWithoutRoot,
  type Repair,
  sendCodes,
  sendWaiting,
} from './repairs';

const longWait = 15 * 60_000;

export type PhoneTroubleKind =
  'access' | 'codes' | 'waiting' | 'messages' | 'root-refused' | 'root-gone' | 'battery';

export type Trouble = {
  readonly kind: PhoneTroubleKind;
  readonly title: string;
  readonly reason: string;
  readonly action: string;
  readonly repair: Repair;
};

const rootTroubles: Partial<Record<NonNullable<ServiceState['root']>['use'], Trouble>> = {
  refused: {
    kind: 'root-refused',
    title: t`Root is no longer allowed for tsynapse`,
    reason: t`Until you allow it again, everything works without root.`,
    action: t`Ask for root again`,
    repair: askRootAgain,
  },
  gone: {
    kind: 'root-gone',
    title: t`This phone has no root any more`,
    reason: t`tsynapse works without it now.`,
    action: t`Continue without root`,
    repair: goOnWithoutRoot,
  },
};

export function troublesOf(state: ServiceState, now: number): readonly Trouble[] {
  const { waitingNotifications: waiting, waitingSince } = state;
  const wasTakenAway = (step: RootStep) =>
    state.root?.use === 'on' && state.root.leftAlone.includes(step);
  const troubles: Trouble[] = [];
  if (!state.mirrorAllowed && !wasTakenAway('access')) {
    troubles.push({
      kind: 'access',
      title: t`This phone does not send its notifications`,
      reason: t`Android does not let tsynapse read them.`,
      action: t`Allow access`,
      repair: allowAccess,
    });
  }
  if (state.mirrorAllowed && state.missesOneTimeCodes) {
    troubles.push({
      kind: 'codes',
      title: t`Android hides one-time codes on this phone`,
      reason: t`Your other devices see only who sent them.`,
      ...sendCodes(state.root),
    });
  }
  if (waiting > 0 && waitingSince !== null && now - waitingSince > longWait) {
    const time = clockTime(waitingSince, now);
    troubles.push({
      kind: 'waiting',
      title: plural(waiting, {
        one: `# notification waits since ${time}`,
        other: `# notifications wait since ${time}`,
      }),
      reason: t`The phone tries again by itself.`,
      action: t`Send now`,
      repair: sendWaiting,
    });
  }
  if (!state.notificationsAllowed && !wasTakenAway('messages')) {
    troubles.push({
      kind: 'messages',
      title: t`Messages cannot appear on this phone`,
      reason: t`Android does not let tsynapse show notifications.`,
      action: t`Allow messages`,
      repair: allowMessages,
    });
  }
  const rootTrouble = state.root ? rootTroubles[state.root.use] : undefined;
  if (rootTrouble) troubles.push(rootTrouble);
  if (!state.batteryUnrestricted && !wasTakenAway('battery')) {
    troubles.push({
      kind: 'battery',
      title: t`Android may stop tsynapse in the background`,
      reason: t`Notifications arrive late while the phone sleeps.`,
      action: t`Allow it`,
      repair: allowBattery,
    });
  }
  return troubles;
}
