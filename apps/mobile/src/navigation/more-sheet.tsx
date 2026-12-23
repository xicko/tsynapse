import { Server, Settings } from '@tamagui/lucide-icons';
import { BottomSheet, Group, Row } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';

import { SheetScroll } from '@/components/sheet-scroll';

import type { Tab, TabName } from './tabs';

const sheetId = 'more-sheet';
const pages = [
  {
    name: 'nodes',
    title: 'Computers',
    about: 'Which ones run the node, and what they allow',
    icon: Server,
  },
  { name: 'settings', title: 'Settings', about: 'This app and the hub', icon: Settings },
] as const;

const about: Readonly<Record<TabName, string>> = {
  devices: 'Everything on your tailnet',
  notifications: 'From every phone and computer',
  agents: 'Claude and Codex on your computers',
  message: 'Texts for every device',
  storage: 'Send a file to every device',
  terminal: 'A shell on each computer',
  shell: 'Android phones over ADB',
  crons: 'Reminders and health checks',
};

export type Destination = TabName | (typeof pages)[number]['name'];

type MorePayload = {
  readonly tabs: readonly Tab[];
  readonly problems: Readonly<Partial<Record<Destination, string>>>;
};

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'more-sheet': SheetDefinition<{
      payload: MorePayload;
      returnValue: Destination | undefined;
    }>;
  }
}

export function chooseDestination(payload: MorePayload): Promise<Destination | undefined> {
  return SheetManager.show(sheetId, { payload });
}

const choose = (name: Destination) => void SheetManager.hide(sheetId, { payload: name });

export function MoreSheet({ payload }: SheetProps<'more-sheet'>) {
  return (
    <BottomSheet id={sheetId} title="More">
      <SheetScroll>
        <Group>
          {payload?.tabs.map(({ name, title, icon }) => (
            <Row
              key={name}
              title={title}
              problem={payload.problems[name]}
              detail={about[name]}
              icon={icon}
              onPress={() => choose(name)}
            />
          ))}
          {pages.map(({ name, title, about: detail, icon }) => (
            <Row
              key={name}
              title={title}
              problem={payload?.problems[name]}
              detail={detail}
              icon={icon}
              onPress={() => choose(name)}
            />
          ))}
        </Group>
      </SheetScroll>
    </BottomSheet>
  );
}
