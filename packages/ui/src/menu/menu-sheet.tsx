import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';

import { BottomSheet } from '../components/bottom-sheet';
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
  return (
    <BottomSheet id={sheetId} title={payload?.title ?? ''}>
      <Group>
        {payload?.items.map((item) => (
          <Row
            key={item.name}
            title={item.label}
            detail={item.blocked}
            icon={item.icon}
            danger={item.danger ?? false}
            disabled={item.blocked !== undefined}
            trailing={null}
            onPress={() => void choose(item)}
          />
        ))}
      </Group>
    </BottomSheet>
  );
}
