import { Button, Card, Reveal, Section, Text } from '@tsynapse/ui';
import { Checkbox } from '@tsynapse/ui/choices/checkbox';
import { useState } from 'react';
import { XStack } from 'tamagui';

export type TakenRow = {
  readonly key: string;
  readonly label: string;
  readonly explanation?: string;
  readonly error?: string | undefined;
  readonly isGoing?: boolean;
};

type TakeOverProps = {
  readonly label: string;
  readonly note?: string | undefined;
  readonly rows: readonly TakenRow[];
  readonly take: (count: number) => string;
  readonly busy: boolean;
  readonly onTake: (keys: readonly string[]) => void;
};

export function TakeOver({ label, note, rows, take, busy, onTake }: TakeOverProps) {
  const [skipped, setSkipped] = useState<ReadonlySet<string>>(new Set());
  const chosen = rows
    .filter(({ key, isGoing }) => !isGoing && !skipped.has(key))
    .map(({ key }) => key);
  const choose = (key: string, isChosen: boolean) =>
    setSkipped((before) => {
      const after = new Set(before);
      if (isChosen) after.delete(key);
      else after.add(key);
      return after;
    });
  return (
    <Reveal open={rows.length > 0 || note !== undefined} inGap="$5">
      <Section label={label}>
        {note ? (
          <Text px="$1" fontSize="$2" color="$textMuted">
            {note}
          </Text>
        ) : null}
        {rows.length > 0 ? (
          <>
            <Card p="$2" gap="$0">
              {rows.map(({ key, isGoing = false, ...row }) => (
                <Checkbox
                  key={key}
                  {...row}
                  value={isGoing || !skipped.has(key)}
                  busy={isGoing}
                  disabled={isGoing}
                  onChange={(isChosen) => choose(key, isChosen)}
                />
              ))}
            </Card>
            <XStack>
              <Button
                look="outline"
                busy={busy}
                disabled={chosen.length === 0}
                onPress={() => onTake(chosen)}
              >
                {take(chosen.length)}
              </Button>
            </XStack>
          </>
        ) : null}
      </Section>
    </Reveal>
  );
}
