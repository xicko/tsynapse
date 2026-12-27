import { t } from '@lingui/core/macro';
import type { Tag } from '@tsynapse/api';
import { Pencil, Trash2 } from '@tamagui/lucide-icons';
import { Row, type MenuItem } from '@tsynapse/ui';

import { ruleItem } from '@/features/rules/rule-start';
import { openSheet } from '@/sheets/open-sheet';

import { deedOf, isGone, lastTapOf } from './tag-words';
import { useDeleteTag } from './tags-queries';

function useTagMenu(tag: Tag): readonly MenuItem[] {
  const remove = useDeleteTag(tag);
  return [
    { name: 'edit', label: t`Edit`, icon: Pencil, run: () => editTag(tag) },
    ruleItem({ trigger: 'tag', tag: tag.id }),
    { name: 'delete', label: t`Delete`, icon: Trash2, danger: true, run: remove },
  ];
}

function editTag(tag: Tag): void {
  void openSheet('tag-sheet', { tag });
}

export function TagRow({ tag, now }: { readonly tag: Tag; readonly now: number }) {
  const gone = isGone(tag);
  const tapped = lastTapOf(tag, now);
  return (
    <Row
      title={tag.name}
      icon="tags"
      problem={gone ? deedOf(tag) : undefined}
      detail={gone ? tapped : `${deedOf(tag)} · ${tapped}`}
      actions={useTagMenu(tag)}
      onPress={() => editTag(tag)}
    />
  );
}
