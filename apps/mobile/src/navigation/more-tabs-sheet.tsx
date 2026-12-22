import { BottomSheet, palette } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { Button, YGroup } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';

import { touchTarget } from './arrange-tabs';
import type { Tab } from './tabs';

const sheetId = 'more-tabs-sheet';

const focusRing = {
  outlineColor: palette.brand[8],
  outlineStyle: 'solid',
  outlineWidth: 2,
  outlineOffset: -2,
} as const;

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
        <YGroup gap="$0.5">
          {tabs.map(({ name, title, icon }) => (
            <Button
              key={name}
              justify="flex-start"
              height="auto"
              minH={touchTarget}
              py="$2"
              icon={icon}
              focusVisibleStyle={focusRing}
              onPress={() => void SheetManager.hide(sheetId, { payload: name })}
            >
              {title}
            </Button>
          ))}
        </YGroup>
      </SheetScroll>
    </BottomSheet>
  );
}
