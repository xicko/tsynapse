import type { Tag } from '@tsynapse/api';
import { Nfc, Pencil, Trash2 } from '@tamagui/lucide-icons';
import { confirm, Row, type MenuItem } from '@tsynapse/ui';
import { SheetManager } from 'react-native-actions-sheet';

import { deedOf, isGone, lastTapOf } from './tag-words';
import { useDeleteTag } from './tags-queries';

function useTagMenu(tag: Tag): readonly MenuItem[] {
  const { mutate } = useDeleteTag(tag);
  const askAndDelete = async () => {
    const agreed = await confirm({
      title: `Delete ${tag.name}?`,
      message: 'Its sticker does nothing any more. You can use the sticker for a new tag.',
      confirmLabel: 'Delete',
      destroys: true,
    });
    if (agreed) mutate();
  };
  return [
    { name: 'edit', label: 'Edit', icon: Pencil, run: () => editTag(tag) },
    {
      name: 'delete',
      label: 'Delete',
      icon: Trash2,
      danger: true,
      run: () => void askAndDelete(),
    },
  ];
}

function editTag(tag: Tag): void {
  void SheetManager.show('tag-sheet', { payload: { tag } });
}

export function TagRow({ tag, now }: { readonly tag: Tag; readonly now: number }) {
  const gone = isGone(tag);
  const tapped = lastTapOf(tag, now);
  return (
    <Row
      title={tag.name}
      icon={Nfc}
      problem={gone ? deedOf(tag) : undefined}
      detail={gone ? tapped : `${deedOf(tag)} · ${tapped}`}
      actions={useTagMenu(tag)}
      onPress={() => editTag(tag)}
    />
  );
}
