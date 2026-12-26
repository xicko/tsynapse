import { Check } from '@tamagui/lucide-icons';
import {
  ScrollView,
  SheetManager,
  type SheetDefinition,
  type SheetProps,
} from 'react-native-actions-sheet';

import { BottomSheet } from '../components/bottom-sheet';
import { useSheetScrollLimit } from '../components/dialog-window';
import { Group, Row } from '../components/list';

import type { MenuItem } from './open-menu';

const sheetId = 'menu-sheet';

type OfferedItems = { readonly title: string; readonly items: readonly MenuItem[] };

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'menu-sheet': SheetDefinition<{ payload: OfferedItems }>;
  }
}

async function choose({ run }: MenuItem): Promise<void> {
  await SheetManager.hide(sheetId);
  run();
}

export function MenuSheet({ payload }: SheetProps<'menu-sheet'>) {
  const maxHeight = useSheetScrollLimit();
  return (
    <BottomSheet id={sheetId} title={payload?.title ?? ''}>
      <ScrollView style={{ maxHeight }} keyboardShouldPersistTaps="handled">
        <Group>
          {payload?.items.map((item) => (
            <Row
              key={item.name}
              title={item.label}
              titleLines={2}
              detail={item.blocked ?? item.detail}
              icon={item.icon}
              danger={item.danger ?? false}
              disabled={item.blocked !== undefined}
              shown={item.chosen}
              trailing={item.chosen ? <Check size={18} color="$accentText" /> : null}
              onPress={() => void choose(item)}
            />
          ))}
        </Group>
      </ScrollView>
    </BottomSheet>
  );
}
