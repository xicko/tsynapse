import { Check } from '@tamagui/lucide-icons';
import { YStack } from 'tamagui';

import { BottomSheet } from '../components/bottom-sheet';
import { Group } from '../components/group';
import { Row } from '../components/list';
import { withoutPicture } from '../components/row-picture';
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
      <YStack gap="$3">
        {partsOf(payload?.items ?? []).map(({ items }) => (
          <Group key={items[0]?.name}>
            {items.map((item) => (
              <Row
                key={item.name}
                title={item.label}
                titleLines={2}
                detail={item.blocked ?? item.detail}
                icon={item.icon ?? withoutPicture('its menu gives it none')}
                danger={item.danger ?? false}
                disabled={item.blocked !== undefined}
                shown={item.chosen}
                trailing={item.chosen ? <Check size="$icon.standard" color="$accentText" /> : null}
                onPress={() => void choose(item)}
              />
            ))}
          </Group>
        ))}
      </YStack>
    </BottomSheet>
  );
}
