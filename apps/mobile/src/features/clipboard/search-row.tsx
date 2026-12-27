import { t } from '@lingui/core/macro';
import { Trash2 } from '@tamagui/lucide-icons';
import { confirm, IconButton, SearchField } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import { useDeleteClips } from './clip-queries';

type SearchRowProps = {
  readonly typed: string;
  readonly onType: (text: string) => void;
};

export function SearchRow({ typed, onType }: SearchRowProps) {
  const { mutate: deleteAll, isPending } = useDeleteClips();

  const askToDelete = async () => {
    const agreed = await confirm({
      title: t`Delete all of it?`,
      message: t`The hub forgets every text that is not pinned. What a device took already stays there.`,
      confirmLabel: t`Delete`,
      icon: 'delete',
      because: 'lost',
    });
    if (agreed) deleteAll();
  };

  return (
    <XStack gap="$2">
      <SearchField label={t`Search`} maxLength={100} value={typed} onChange={onType} />
      <IconButton
        label={t`Delete all`}
        icon={Trash2}
        look="secondary"
        busy={isPending}
        onPress={() => void askToDelete()}
      />
    </XStack>
  );
}
