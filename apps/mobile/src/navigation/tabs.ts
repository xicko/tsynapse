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
  { name: 'devices', title: 'Devices', icon: MonitorSmartphone },
  { name: 'notifications', title: 'Notifications', icon: Bell },
  { name: 'agents', title: 'Agents', icon: Bot },
  { name: 'message', title: 'Notes', icon: MessageCircle },
  { name: 'storage', title: 'Files', icon: Folder },
] as const;

export const otherTabs = [
  { name: 'terminal', title: 'Terminals', icon: SquareTerminal },
  { name: 'crons', title: 'Schedules', icon: Clock },
  { name: 'copied', title: 'Copied', icon: ClipboardCopy },
] as const;

type Place = (typeof dailyTabs | typeof otherTabs)[number];
type AtMostEight = readonly [Place, Place?, Place?, Place?, Place?, Place?, Place?, Place?];

export const tabs = [...dailyTabs, ...otherTabs] as const satisfies AtMostEight;

export type Tab = (typeof tabs)[number];
export type TabName = Tab['name'];

export function tabNamed(wanted: unknown): Tab | undefined {
  return tabs.find(({ name }) => name === wanted);
}
