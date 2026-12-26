import type { PackageList } from '@tsynapse/api';
import { Button, Card, Section } from '@tsynapse/ui';
import { useState } from 'react';
import { Text, XStack } from 'tamagui';

import { PlainText } from '@/features/agents/text/plain-text-view';

import { kindOf } from './programs-words';

const shownAtFirst = 20;

type ProgramListProps = {
  readonly title: string;
  readonly packages: PackageList['packages'];
  readonly note?: string | undefined;
  readonly trouble?: string | undefined;
  readonly whole?: boolean;
};

export function ProgramList({ title, packages, note, trouble, whole = false }: ProgramListProps) {
  const [all, setAll] = useState(false);
  const shown = all || whole ? packages : packages.slice(0, shownAtFirst);
  return (
    <Section label={title}>
      {trouble ? (
        <Text px="$1" fontSize="$2" color="$warningText">
          {trouble}
        </Text>
      ) : null}
      {note ? (
        <Text px="$1" fontSize="$2" color="$textMuted">
          {note}
        </Text>
      ) : null}
      {shown.length > 0 ? (
        <Card py="$2" gap="$1">
          {shown.map((entry) => (
            <XStack key={`${entry.kind}:${entry.name}`} items="center" gap="$3" minH={32}>
              <PlainText flex={1} minW={0} fontSize="$3">
                {entry.name}
              </PlainText>
              <Text fontSize="$2" color="$textMuted">
                {kindOf(entry)}
              </Text>
            </XStack>
          ))}
        </Card>
      ) : null}
      {shown.length < packages.length ? (
        <Button look="outline" self="flex-start" onPress={() => setAll(true)}>
          {`Show all ${packages.length}`}
        </Button>
      ) : null}
    </Section>
  );
}
