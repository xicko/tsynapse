import type { Notification } from '@tsynapse/api';
import { Ban, Copy, Filter, Info, ListChecks, Trash2 } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';
import { SheetManager } from 'react-native-actions-sheet';

import { copyText } from '@/components/copy-text';

import type { NotificationApp } from './notification-filter';
import { appNameOf } from './notification-text';

type NotificationMenu = {
  readonly notification: Notification;
  readonly alike: number;
  readonly onOpen: () => void;
  readonly onChoose: () => void;
  readonly onOnly: (app: NotificationApp) => void;
  readonly onAway: () => void;
};

export const textOf = ({ title, body }: Pick<Notification, 'title' | 'body'>) =>
  [title, body].filter(Boolean).join('\n');

export async function blockApp(appId: string): Promise<void> {
  await SheetManager.show('notification-rule-sheet', { payload: { kind: 'app', pattern: appId } });
}

export function notificationMenu({
  notification,
  alike,
  onOpen,
  onChoose,
  onOnly,
  onAway,
}: NotificationMenu): readonly MenuItem[] {
  const { appId } = notification;
  const onlyThisApp = () => onOnly({ id: appId, name: appNameOf(notification) });
  return [
    { name: 'open', label: 'Details', icon: Info, run: onOpen },
    {
      name: 'copy',
      label: 'Copy text',
      icon: Copy,
      run: () => void copyText(textOf(notification), 'Text'),
    },
    { name: 'choose', label: 'Select', icon: ListChecks, run: onChoose },
    { name: 'only', label: 'Only this app', icon: Filter, run: onlyThisApp },
    { name: 'block', label: 'Block this app', icon: Ban, run: () => void blockApp(appId) },
    {
      name: 'delete',
      label: alike > 0 ? `Delete ${alike + 1}` : 'Delete',
      icon: Trash2,
      danger: true,
      run: onAway,
    },
  ];
}
