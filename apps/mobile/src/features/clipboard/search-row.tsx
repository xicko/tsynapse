import { Trash2 } from '@tamagui/lucide-icons';
import { Button, confirm, SearchField } from '@tsynapse/ui';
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
      title: 'Delete all of it?',
      message:
        'The hub forgets every text that is not pinned. What a device took already stays there.',
      confirmLabel: 'Delete',
      destroys: true,
    });
    if (agreed) deleteAll();
  };

  return (
    <XStack gap="$2">
      <SearchField label="Search" maxLength={100} value={typed} onChange={onType} />
      <Button
        width={44}
        height={44}
        p={0}
        aria-label="Delete all"
        icon={Trash2}
        busy={isPending}
        onPress={() => void askToDelete()}
      />
    </XStack>
  );
}
