import { t } from '@lingui/core/macro';
import type { Notification } from '@tsynapse/api';

type Named = Pick<Notification, 'appId' | 'appName'>;
type Titled = Named & Pick<Notification, 'title' | 'conversation'>;

export function appNameOf({ appId, appName }: Named): string {
  return appName || appId;
}

export function headingOf(notification: Titled): string {
  return notification.title || notification.conversation || appNameOf(notification);
}

export function conversationOf({ title, conversation }: Titled): string | undefined {
  return conversation && title && conversation !== title ? conversation : undefined;
}

export const withTextIn = (name: string, text: string | undefined): string =>
  text ? t`“${text}” in ${name}` : name;
