import type { Notification, NotificationButton } from '@tsynapse/api';

type Shown = Pick<Notification, 'id' | 'deviceId' | 'appId' | 'dismissedAt' | 'alsoOn'>;

const everyPlaceOf = (shown: Shown) => [shown, ...(shown.alsoOn ?? [])];

export const idsOfMessage = (shown: Shown) => everyPlaceOf(shown).map(({ id }) => id);

export const devicesOf = (shown: Shown) => [
  ...new Set(everyPlaceOf(shown).map(({ deviceId }) => deviceId)),
];

export const appIdsOf = (shown: Shown) => [
  ...new Set(everyPlaceOf(shown).map(({ appId }) => appId)),
];

export const dismissedAtOf = (shown: Shown) =>
  everyPlaceOf(shown).find(({ dismissedAt }) => dismissedAt)?.dismissedAt;

export type Offer = {
  readonly notificationId: string;
  readonly deviceId: string;
  readonly answerable: boolean;
  readonly buttons: readonly NotificationButton[];
};

export function offerOf(notification: Notification): Offer | undefined {
  const offers = [notification, ...(notification.alsoOn ?? [])]
    .filter(({ dismissedAt }) => !dismissedAt)
    .map(({ id, deviceId, answerable = false, buttons = [] }) => ({
      notificationId: id,
      deviceId,
      answerable,
      buttons,
    }));
  return (
    offers.find(({ answerable }) => answerable) ?? offers.find(({ buttons }) => buttons.length > 0)
  );
}

export function firstPlaceOf(shown: Shown): string {
  const [first] = everyPlaceOf(shown)
    .map(({ deviceId, appId }) => JSON.stringify([deviceId, appId]))
    .sort();
  return first ?? '';
}

export function oncePerMessage(notifications: readonly Notification[]): readonly Notification[] {
  const loaded = new Set(notifications.map(({ id }) => id));
  const listed = new Set<string>();
  return notifications.filter(({ copyOf }) => {
    if (!copyOf) return true;
    if (loaded.has(copyOf) || listed.has(copyOf)) return false;
    listed.add(copyOf);
    return true;
  });
}
