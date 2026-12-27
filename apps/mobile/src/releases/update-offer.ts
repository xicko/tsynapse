import { t } from '@lingui/core/macro';
import type { AppUpdates, AppUpdateState } from 'tsynapse-native';
import { create } from 'zustand';

import type { DesktopShell, DesktopState } from '@/desktop/desktop-shell';

import { updateText, whileAndroidInstalls, withLastTime } from './update-texts';

export type OfferPhase = 'asks' | 'downloads' | 'installs' | 'failed';

export type UpdateOffer = {
  readonly release: string;
  readonly phase: OfferPhase;
  readonly text: string;
  readonly percent?: number;
  readonly install: () => void;
  readonly later: () => void;
};

type OfferStore = { readonly offer: UpdateOffer | undefined };

export const useUpdateOfferStore = create<OfferStore>(() => ({ offer: undefined }));

const phases: Readonly<Partial<Record<AppUpdateState['step'], OfferPhase>>> = {
  'switched-off': 'asks',
  'waits-for-rest': 'asks',
  confirm: 'asks',
  downloading: 'downloads',
  installing: 'installs',
  'hub-away': 'failed',
  'phone-full': 'failed',
  damaged: 'failed',
  untrusted: 'failed',
  refused: 'failed',
};

const closesForAMoment = t`The app closes for a moment.`;

function textOnAndroid(phase: OfferPhase, state: AppUpdateState): string {
  if (phase === 'asks') return withLastTime(closesForAMoment, state.tookMillis);
  if (phase === 'installs') return whileAndroidInstalls(state.tookMillis);
  if (phase === 'downloads') return t`It comes from your hub.`;
  return updateText(state, 'unknown')?.text ?? '';
}

export function offerOnAndroid(
  state: AppUpdateState | undefined,
  updates: AppUpdates,
): UpdateOffer | undefined {
  const phase = state && phases[state.step];
  if (!phase || !state.release) return undefined;
  const { release, doneBytes, sizeBytes } = state;
  return {
    release,
    phase,
    text: textOnAndroid(phase, state),
    ...(phase === 'downloads' && sizeBytes
      ? { percent: Math.floor((doneBytes / sizeBytes) * 100) }
      : {}),
    install: () => updates.installNow(),
    later: () => updates.later(),
  };
}

const startsAgain = t`The app closes and opens again by itself.`;
const endsPrograms = t`Terminals and agents that this app runs on this computer end.`;

const notInstalled = (release: string, reason: string) =>
  t`Version ${release} was not installed: ${reason}.`;

function runsPrograms({ nodeReport: { status } }: DesktopState): boolean {
  if (status.state !== 'linked') return false;
  return status.capabilities.includes('terminal') || status.capabilities.includes('agent');
}

export function offerOnDesktop(
  state: DesktopState | undefined,
  shell: DesktopShell,
  report: (error: unknown) => void,
): UpdateOffer | undefined {
  if (!state) return undefined;
  const { update } = state;
  const actions = {
    install: () => void shell.installUpdate().catch(report),
    later: () => void shell.putOffUpdate().catch(report),
  };
  switch (update.step) {
    case 'on-hub':
    case 'ready': {
      const text = runsPrograms(state) ? `${startsAgain} ${endsPrograms}` : startsAgain;
      return { release: update.release, phase: 'asks', text, ...actions };
    }
    case 'downloading':
      return {
        release: update.release,
        phase: 'downloads',
        text: t`It comes from your hub.`,
        percent: update.percent,
        ...actions,
      };
    case 'installing':
      return { release: update.release, phase: 'installs', text: startsAgain, ...actions };
    case 'failed':
      return {
        release: update.release,
        phase: 'failed',
        text: notInstalled(update.release, update.reason),
        ...actions,
      };
    case 'unknown':
    case 'hub-away':
    case 'nothing-newer':
    case 'put-off':
      return undefined;
  }
}
