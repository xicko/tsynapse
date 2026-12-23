import {
  Bell,
  Bot,
  Box,
  Clock,
  Layers2,
  MessageCircle,
  MonitorSmartphone,
  Terminal,
  TerminalSquare,
} from '@tamagui/lucide-icons';

export const tabs = [
  { name: 'devices', title: 'Devices', icon: MonitorSmartphone },
  { name: 'notifications', title: 'Notifications', icon: Bell },
  { name: 'app-control', title: 'App Control', icon: Layers2 },
  { name: 'agents', title: 'Agents', icon: Bot },
  { name: 'shell', title: 'Shell', icon: TerminalSquare },
  { name: 'terminal', title: 'Terminals', icon: Terminal },
  { name: 'message', title: 'Message', icon: MessageCircle },
  { name: 'storage', title: 'Storage', icon: Box },
  { name: 'crons', title: 'Crons', icon: Clock },
] as const;

export type Tab = (typeof tabs)[number];
