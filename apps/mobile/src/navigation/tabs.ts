import { t } from '@lingui/core/macro';
import {
  Bell,
  Bot,
  ClipboardCopy,
  Clock,
  Folder,
  MessageCircle,
  MonitorSmartphone,
  SquareTerminal,
} from '@tamagui/lucide-icons';

export const dailyTabs = [
  { name: 'devices', title: t`Devices`, icon: MonitorSmartphone },
  { name: 'notifications', title: t`Notifications`, icon: Bell },
  { name: 'agents', title: t`Agents`, icon: Bot },
  { name: 'message', title: t`Chat`, icon: MessageCircle },
  { name: 'storage', title: t`Files`, icon: Folder },
] as const;

export const otherTabs = [
  { name: 'terminal', title: t`Terminals`, icon: SquareTerminal },
  { name: 'crons', title: t`Schedules`, icon: Clock },
  {
    name: 'copied',
    title: t({ message: 'Copied', context: 'the page with what was copied' }),
    icon: ClipboardCopy,
  },
] as const;

type Place = (typeof dailyTabs | typeof otherTabs)[number];
type AtMostEight = readonly [Place, Place?, Place?, Place?, Place?, Place?, Place?, Place?];

export const tabs = [...dailyTabs, ...otherTabs] as const satisfies AtMostEight;

export type Tab = (typeof tabs)[number];
export type TabName = Tab['name'];

export function tabNamed(wanted: unknown): Tab | undefined {
  return tabs.find(({ name }) => name === wanted);
}
