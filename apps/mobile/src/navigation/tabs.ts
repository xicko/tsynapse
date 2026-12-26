import {
  Bell,
  Bot,
  ClipboardCopy,
  Clock,
  Folder,
  MessageCircle,
  MonitorSmartphone,
  Server,
  Smartphone,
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
  { name: 'shell', title: 'Phone control', short: 'Phone', icon: Smartphone },
  { name: 'crons', title: 'Schedules', icon: Clock },
  { name: 'nodes', title: 'Computers', icon: Server },
  { name: 'copied', title: 'Copied', icon: ClipboardCopy },
] as const;

export const tabs = [...dailyTabs, ...otherTabs] as const;

export type Tab = (typeof tabs)[number];
export type TabName = Tab['name'];

export function tabNamed(wanted: unknown): Tab | undefined {
  return tabs.find(({ name }) => name === wanted);
}
