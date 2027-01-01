import { t } from '@lingui/core/macro';
import type { AppUpdates, AppUpdateState } from 'tsynapse-native';
import { create } from 'zustand';

import type { DesktopShell, DesktopState } from '@/desktop/desktop-shell';

import { rememberStart } from './update-memory';
import { sizeAndTime, updateText, whileAndroidInstalls } from './update-texts';

export type OfferPhase = 'asks' | 'downloads' | 'installs' | 'failed';

export type UpdateOffer = {
  readonly release: string;
  readonly phase: OfferPhase;
  readonly text: string;
  readonly facts?: string;
  readonly percent?: number;
  readonly putOffAt?: number;
  readonly install: () => void;
  readonly later: () => void;
};

type Silence = { readonly phase: 'away'; readonly text: string };

export type Heard = UpdateOffer | Silence | undefined;

type OfferStore = {
  readonly offer: UpdateOffer | undefined;
  readonly isPressed: boolean;
  readonly isStarting: boolean;
  readonly isShown: boolean;
  readonly hear: (heard: Heard) => void;
  readonly press: () => void;
};

function whileAway(
  before: UpdateOffer | undefined,
  isPressed: boolean,
  text: string,
): UpdateOffer | undefined {
  if (!before || (before.phase === 'asks' && !isPressed)) return before;
  const { release, install, later } = before;
  return { release, phase: 'failed', text, install, later };
}

export const useUpdateOfferStore = create<OfferStore>((set, get) => ({
  offer: undefined,
  isPressed: false,
  isStarting: false,
  isShown: false,
  hear: (heard) =>
    set(({ offer: before, isPressed }) => {
      const offer = heard?.phase === 'away' ? whileAway(before, isPressed, heard.text) : heard;
      const isUnderWay = offer !== undefined && offer.phase !== 'asks';
      return { offer, isStarting: false, isPressed: isPressed && isUnderWay };
    }),
  press: () => {
    const { offer } = get();
    if (!offer) return;
    set({ isPressed: true, isStarting: true });
    rememberStart(offer.release);
    offer.install();
  },
}));

const phases: Readonly<Partial<Record<AppUpdateState['step'], OfferPhase>>> = {
  'switched-off': 'asks',
  'put-off': 'asks',
  'waits-for-trial': 'asks',
  'waits-for-wifi': 'asks',
  'waits-for-rest': 'asks',
  confirm: 'asks',
  downloading: 'downloads',
  installing: 'installs',
  'phone-full': 'failed',
  damaged: 'failed',
  untrusted: 'failed',
  refused: 'failed',
};

const putOffByLater: readonly AppUpdateState['step'][] = [
  'switched-off',
  'put-off',
  'waits-for-rest',
  'confirm',
];

const badTrials = ['failed', 'silent'];

export const isBadTrial = (state: string | undefined): boolean =>
  state !== undefined && badTrials.includes(state);

const closesForAMoment = t`The app closes for a moment.`;

function trialText({ step, trial }: AppUpdateState): string | undefined {
  if (step !== 'waits-for-trial') return undefined;
  const first = trial?.triedBy;
  return first
    ? t`${first} tries this version first. You do not have to wait for it.`
    : t`Another phone tries this version first. You do not have to wait for it.`;
}

function question(state: AppUpdateState): string {
  const isThere = state.sizeBytes !== null && state.doneBytes >= state.sizeBytes;
  const overMobileData = state.needsWifi && !isThere ? t`It comes over mobile data.` : undefined;
  return [trialText(state), overMobileData, closesForAMoment].filter(Boolean).join(' ');
}

function textOnAndroid(phase: OfferPhase, state: AppUpdateState): string {
  if (phase === 'asks') return question(state);
  if (phase === 'installs') return whileAndroidInstalls(state.tookMillis);
  if (phase === 'downloads') return t`It comes from your hub.`;
  return updateText(state, 'unknown')?.text ?? '';
}

export function offerOnAndroid(state: AppUpdateState | undefined, updates: AppUpdates): Heard {
  if (!state) return undefined;
  const { step, release, doneBytes, sizeBytes, tookMillis, putOffAt, trial } = state;
  if (step === 'hub-away') {
    return { phase: 'away', text: updateText(state, 'unknown')?.text ?? '' };
  }
  const phase = phases[step];
  if (!phase || !release) return undefined;
  if (step === 'waits-for-trial' && isBadTrial(trial?.state)) return undefined;
  return {
    release,
    phase,
    text: textOnAndroid(phase, state),
    ...(phase === 'asks' ? { facts: sizeAndTime(sizeBytes, tookMillis) } : {}),
    ...(phase === 'downloads' && sizeBytes
      ? { percent: Math.floor((doneBytes / sizeBytes) * 100) }
      : {}),
    ...(putOffAt === null ? {} : { putOffAt }),
    install: () => updates.installNow(),
    later: () => {
      if (putOffByLater.includes(step)) updates.later();
    },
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

type OnDesktop = {
  readonly state: DesktopState | undefined;
  readonly shell: DesktopShell;
  readonly report: (error: unknown) => void;
  readonly sizeBytes?: number | undefined;
  readonly tookMillis?: number | undefined;
};

export function offerOnDesktop(here: OnDesktop): Heard {
  const { state, shell, report, sizeBytes, tookMillis } = here;
  if (!state) return undefined;
  const { update } = state;
  const actions = {
    install: () => void shell.installUpdate().catch(report),
    later: () => void shell.putOffUpdate().catch(report),
  };
  switch (update.step) {
    case 'on-hub':
    case 'put-off':
    case 'ready': {
      const text = runsPrograms(state) ? `${startsAgain} ${endsPrograms}` : startsAgain;
      const facts = sizeAndTime(sizeBytes, tookMillis);
      return { release: update.release, phase: 'asks', text, facts, ...actions };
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
    case 'hub-away': {
      const { reason } = update;
      return { phase: 'away', text: t`The new version did not come: ${reason}.` };
    }
    case 'unknown':
    case 'nothing-newer':
      return undefined;
  }
}
