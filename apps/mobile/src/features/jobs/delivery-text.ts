import type { DeliveryTarget, JobRun } from '@tsynapse/api';

const justStarted = 10_000;
const mostNamed = 3;

type NameOf = (deviceId: string) => string | undefined;

function named(targets: readonly DeliveryTarget[], nameOf: NameOf): string {
  const names = targets.map(({ deviceId }) => (deviceId ? (nameOf(deviceId) ?? '…') : 'ntfy'));
  const others = names.length - mostNamed;
  if (others <= 0) return names.join(', ');
  return `${names.slice(0, mostNamed).join(', ')} and ${others} more`;
}

function counted(targets: readonly DeliveryTarget[]): string {
  const devices = targets.filter(({ deviceId }) => deviceId).length;
  const amount = devices === 1 ? '1 device' : `${devices} devices`;
  if (devices === targets.length) return amount;
  return devices === 0 ? 'ntfy' : `${amount} and ntfy`;
}

export function deliveryText(
  { delivery, startedAt }: Pick<JobRun, 'delivery' | 'startedAt'>,
  nameOf: NameOf,
  now: number,
): string | undefined {
  if (!delivery) return undefined;
  const { targets } = delivery;
  if (targets.length === 0) return 'No phone is set up for messages';
  const inState = (wanted: DeliveryTarget['state']) =>
    targets.filter(({ state }) => state === wanted);
  const [sent, waiting, dropped] = [inState('sent'), inState('waiting'), inState('dropped')];
  if (waiting.length > 0 && now - Date.parse(startedAt) < justStarted) return 'Sending…';
  return [
    sent.length > 0 && `Sent to ${counted(sent)}`,
    waiting.length > 0 && `Waits for ${named(waiting, nameOf)}`,
    dropped.length > 0 && `Not sent to ${named(dropped, nameOf)}`,
  ]
    .filter(Boolean)
    .join(' · ');
}
