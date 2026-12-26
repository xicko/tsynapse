import { Pencil, Trash2 } from '@tamagui/lucide-icons';
import { Button, confirm } from '@tsynapse/ui';
import { Text, XStack, YStack } from 'tamagui';

import { CopyButton } from '@/features/devices/copy-button';

import { BinButton } from '../bin-button';
import { NoteBubble } from '../note-bubble';
import { useNoteMenu } from '../note-menu';

import { useWaitingStore, type WaitingNote } from './waiting-store';

type WaitingRowProps = {
  readonly note: WaitingNote;
  readonly endsRun: boolean;
  readonly onEdit: (body: string) => void;
};

export function WaitingRow({ note, endsRun, onEdit }: WaitingRowProps) {
  const { id, body, problem } = note;
  const away = useWaitingStore((state) => state.away);
  const { remove, tryAgain } = useWaitingStore.getState();

  const discard = async () => {
    const agreed = await confirm({
      title: 'Discard this note?',
      message: 'It has not reached the hub, and no other device has it.',
      confirmLabel: 'Discard',
      destroys: true,
    });
    if (agreed) remove(id);
  };
  const edit = () => {
    onEdit(body);
    remove(id);
  };
  const others = [
    { name: 'edit', label: 'Edit', icon: Pencil, run: edit },
    {
      name: 'discard',
      label: 'Discard',
      icon: Trash2,
      danger: true,
      run: () => void discard(),
    },
  ];
  const menu = useNoteMenu(body, others);

  return (
    <NoteBubble
      body={body}
      own
      sender="You"
      startsRun={false}
      endsRun={endsRun || problem !== undefined}
      foot={endsRun && !problem ? (away ? 'Waiting for the hub' : 'Sending…') : undefined}
      menu={menu}
      tools={
        <>
          <CopyButton iconOnly label="Copy note" text={body} />
          <BinButton label="Discard note" onPress={() => void discard()} />
        </>
      }
    >
      {problem ? (
        <YStack items="flex-end" gap="$1">
          <Text role="alert" fontSize="$2" color="$dangerText" text="right">
            {`Not sent. ${problem}`}
          </Text>
          <XStack gap="$2">
            <Button look="outline" onPress={edit}>
              Edit
            </Button>
            <Button onPress={() => tryAgain(id)}>Try again</Button>
          </XStack>
        </YStack>
      ) : null}
    </NoteBubble>
  );
}
