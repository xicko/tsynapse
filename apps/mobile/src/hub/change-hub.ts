import { t } from '@lingui/core/macro';
import { Split } from '@tamagui/lucide-icons';
import { confirm } from '@tsynapse/ui';

import { placeOfHub } from './hub-places';
import { useHubStore } from './hub-store';
import { savedRoute } from './saved-route';

export type CheckedHub = {
  readonly hubUrl: string;
  readonly hubId: string | undefined;
};

type Answer = 'along' | 'apart' | 'stay';

async function askWhetherItMoved(before: string, hubUrl: string): Promise<Answer> {
  let otherwise: Answer = 'stay';
  const agrees = await confirm({
    title: t`Is this your hub at a new address?`,
    message: t`The hub at ${hubUrl} says that it is the one from ${before}. If it is, all that you wrote and turned on for it goes along.`,
    confirmLabel: t`Take along`,
    icon: 'agree',
    because: 'access',
    instead: {
      label: t`It is another hub`,
      icon: Split,
      onPress: () => {
        otherwise = 'apart';
      },
    },
  });
  return agrees ? 'along' : otherwise;
}

function whereItWas({ hubUrl, hubId }: CheckedHub, current: string | null) {
  if (hubId === undefined) return undefined;
  const route = current === null ? undefined : savedRoute(current);
  const isInUse = route?.hubId === hubId;
  const before = placeOfHub(hubId) ?? (isInUse ? current : null);
  if (before === null || before === hubUrl) return undefined;
  return { before, namedThis: isInUse && route.others.includes(hubUrl) };
}

export async function changeHub(
  hub: CheckedHub,
  beforehand?: () => Promise<unknown>,
): Promise<boolean> {
  const { hubUrl } = hub;
  const { hubUrl: current, saveHubUrl } = useHubStore.getState();
  const was = whereItWas(hub, current);
  const answer = !was || was.namedThis ? 'along' : await askWhetherItMoved(was.before, hubUrl);
  if (answer === 'stay') return false;
  await beforehand?.();
  saveHubUrl(hubUrl, answer === 'along' ? was?.before : undefined);
  return true;
}
