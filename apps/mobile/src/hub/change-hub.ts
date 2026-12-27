import { placeOfHub } from './hub-places';
import { useHubStore } from './hub-store';
import { savedRoute } from './saved-route';

export type CheckedHub = {
  readonly hubUrl: string;
  readonly hubId: string | undefined;
};

export type MovedAnswer = 'along' | 'apart' | 'stay';
export type AskWhetherItMoved = (before: string, hubUrl: string) => Promise<MovedAnswer>;

function whereItWas({ hubUrl, hubId }: CheckedHub, current: string | null) {
  if (hubId === undefined) return undefined;
  const route = current === null ? undefined : savedRoute(current);
  const isInUse = route?.hubId === hubId;
  const before = placeOfHub(hubId) ?? (isInUse ? current : null);
  if (before === null || before === hubUrl) return undefined;
  return { before, namedThis: isInUse && route.named.includes(hubUrl) };
}

export async function changeHub(
  hub: CheckedHub,
  ask: AskWhetherItMoved,
  beforehand?: () => Promise<unknown>,
): Promise<boolean> {
  const { hubUrl } = hub;
  const { hubUrl: current, saveHubUrl } = useHubStore.getState();
  const was = whereItWas(hub, current);
  const answer = !was || was.namedThis ? 'along' : await ask(was.before, hubUrl);
  if (answer === 'stay') return false;
  await beforehand?.();
  saveHubUrl(hubUrl, answer === 'along' ? was?.before : undefined);
  return true;
}
