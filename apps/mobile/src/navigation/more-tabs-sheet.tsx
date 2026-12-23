import { BottomSheet, Group, Row } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';

import { SheetScroll } from '@/components/sheet-scroll';

import type { Tab } from './tabs';

const sheetId = 'more-tabs-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'more-tabs-sheet': SheetDefinition<{
      payload: readonly Tab[];
      returnValue: Tab['name'] | undefined;
    }>;
  }
}

export function chooseTab(tabs: readonly Tab[]): Promise<Tab['name'] | undefined> {
  return SheetManager.show(sheetId, { payload: tabs });
}

export function MoreTabsSheet({ payload: tabs = [] }: SheetProps<'more-tabs-sheet'>) {
  return (
    <BottomSheet id={sheetId} title="More">
      <SheetScroll>
        <Group>
          {tabs.map(({ name, title, icon }) => (
            <Row
              key={name}
              title={title}
              icon={icon}
              onPress={() => void SheetManager.hide(sheetId, { payload: name })}
            />
          ))}
        </Group>
      </SheetScroll>
    </BottomSheet>
  );
}
