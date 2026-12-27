import { useId, useState } from 'react';
import { YStack } from 'tamagui';

import { FieldNote } from '../components/field-note';
import { Text } from '../components/text';
import { dayText } from './parts/day-text';
import {
  momentSpanText,
  momentSpanWords,
  readMomentSpan,
  type End,
  type MomentSpan,
  type QuickSpan,
} from './parts/moment-spans';
import { pick } from './parts/pick';
import type { FieldOf } from './parts/picker-field';
import { SpanEnds } from './parts/span-ends';

export { momentSpanText, momentSpanWords, readMomentSpan, type MomentSpan, type QuickSpan };

type MomentSpanFieldProps = Omit<FieldOf<MomentSpan>, 'canBeEmpty' | 'changes'> & {
  readonly latest?: string;
  readonly quick?: readonly QuickSpan[];
};

const asItIs = { example: '', parse: () => undefined, shown: (text: string) => text } as const;

export function MomentSpanField({
  label,
  value,
  hint,
  error,
  disabled = false,
  busy = false,
  latest,
  quick = [],
  onChange,
}: MomentSpanFieldProps) {
  const noteId = useId();
  const [isOpening, setIsOpening] = useState(false);
  const open = async (startsAt: End) => {
    setIsOpening(true);
    const picked = await pick(
      {
        title: label,
        value: momentSpanText(value) || undefined,
        writing: asItIs,
        isTyped: false,
        canBeEmpty: true,
        closesAtOnce: false,
        latest,
      },
      async () => {
        const { ChooseMomentSpan } = await import('./parts/choosing');
        return function ChooseEnds(choosing) {
          return <ChooseMomentSpan {...choosing} startsAt={startsAt} quick={quick} />;
        };
      },
    ).finally(() => setIsOpening(false));
    if (picked) onChange(readMomentSpan(picked.value ?? '') ?? {});
  };
  return (
    <YStack gap="$2">
      <Text fontSize="$3" color="$textMuted" aria-hidden>
        {label}
      </Text>
      <SpanEnds
        label={label}
        span={value}
        today={dayText(new Date())}
        wrong={error !== undefined}
        disabled={disabled}
        busy={busy}
        noteId={error || hint ? noteId : undefined}
        onPress={(end) => {
          if (!isOpening) void open(end);
        }}
        onEmpty={(end) => onChange({ ...value, [end]: undefined })}
      />
      <FieldNote id={noteId} hint={hint} error={error} />
    </YStack>
  );
}
