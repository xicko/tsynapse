import { Button, confirm } from '@tsynapse/ui';

import { BinButton } from '../bin-button';
import { NoteCard } from '../note-card';

import { useWaitingStore, type WaitingNote } from './waiting-store';

type WaitingRowProps = {
  readonly note: WaitingNote;
  readonly sender: string | undefined;
  readonly onEdit: (body: string) => void;
};

function stateOf(problem: string | undefined, away: boolean): string {
  if (problem) return 'Not sent';
  return away ? 'Waiting for the hub' : 'Sending…';
}

export function WaitingRow({ note, sender, onEdit }: WaitingRowProps) {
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

  return (
    <NoteCard
      sender={sender ?? 'This device'}
      own
      state={stateOf(problem, away)}
      body={body}
      problem={problem}
      actions={
        <>
          {problem ? (
            <>
              <Button look="ghost" onPress={() => tryAgain(id)}>
                Try again
              </Button>
              <Button look="ghost" onPress={edit}>
                Edit
              </Button>
            </>
          ) : null}
          <BinButton label="Discard note" onPress={() => void discard()} />
        </>
      }
    />
  );
}
