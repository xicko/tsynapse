import { Check } from '@tamagui/lucide-icons';
import { YStack } from 'tamagui';

import { BottomSheet } from '../components/bottom-sheet';
import { Group, Row } from '../components/list';
import { SheetManager, type SheetProps } from '../sheets';

import type { MenuItem } from './open-menu';
import { partsOf } from './parts';

const sheetId = 'menu-sheet';

export type OfferedItems = { readonly title: string; readonly items: readonly MenuItem[] };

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
    </BottomSheet>
  );
}
