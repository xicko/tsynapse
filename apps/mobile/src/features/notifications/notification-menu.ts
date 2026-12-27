import { t } from '@lingui/core/macro';
import type { Notification } from '@tsynapse/api';
import { Ban, Copy, Filter, Info, ListChecks, Trash2 } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';

import { copyText } from '@/components/copy-text';
import { fewWordsOf, makeRuleFrom, ruleItem, type RuleStart } from '@/features/rules/rule-start';
import { openSheet } from '@/sheets/open-sheet';

import type { NotificationApp } from './notification-filter';
import { appNameOf } from './notification-text';
import { oneTimeCodeOf } from './one-time-code';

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

export const holdsCode = (notification: Pick<Notification, 'title' | 'body'>) =>
  oneTimeCodeOf(textOf(notification)) !== undefined;

export async function blockApp(appId: string): Promise<void> {
  await openSheet('notification-rule-sheet', { kind: 'app', pattern: appId });
}

function startOf(notification: Notification): RuleStart {
  const { appId, title = '' } = notification;
  const name = appNameOf(notification);
  const words = fewWordsOf(title);
  const isOnlyItsApp = words.toLowerCase() === name.toLowerCase();
  return {
    trigger: 'message',
    app: { id: appId, name },
    words: isOnlyItsApp ? '' : words,
  };
}

export const makeRuleOf = (notification: Notification) => makeRuleFrom(startOf(notification));

export function notificationMenu({
  notification,
  alike,
  onOpen,
  onChoose,
  onOnly,
  onAway,
}: NotificationMenu): readonly MenuItem[] {
  const { appId } = notification;
  const app = { id: appId, name: appNameOf(notification) };
  return [
    { name: 'open', label: t`Details`, icon: Info, run: onOpen },
    {
      name: 'copy',
      label: t`Copy text`,
      icon: Copy,
      run: () =>
        void copyText(textOf(notification), t`Text`, { isSecret: holdsCode(notification) }),
    },
    { name: 'choose', label: t`Select`, icon: ListChecks, run: onChoose },
    { name: 'only', label: t`Only this app`, icon: Filter, run: () => onOnly(app) },
    ruleItem(startOf(notification)),
    { name: 'block', label: t`Block this app`, icon: Ban, run: () => void blockApp(appId) },
    {
      name: 'delete',
      label: alike > 0 ? t`Delete ${{ count: alike + 1 }}` : t`Delete`,
      icon: Trash2,
      danger: true,
      run: onAway,
    },
  ];
}
