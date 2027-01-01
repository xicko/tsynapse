import { Check, GitFork, Monitor, Pencil, Quote, Undo2, X } from '@tamagui/lucide-icons';
import { QuietButton } from '@tsynapse/ui';
import { QuietActions, type QuietAction } from '@tsynapse/ui/content/quiet-actions';
import { View, XStack, YStack } from 'tamagui';

import { AnswerButton } from '@/components/answer-button';
import { QuietCopy } from '@/components/copy-button';

import type { SomeExamples } from '../../catalog';
import { InLine, nothingHappens, type ShownProps, State } from '../../example';

type AnswersProps = ShownProps & { readonly disabled?: boolean; readonly busy?: boolean };

const Answers = ({ data, ...state }: AnswersProps) => (
  <XStack flexWrap="wrap" gap="$2">
    <AnswerButton look="primary" icon={Check} {...state} onPress={nothingHappens}>
      Allow
    </AnswerButton>
    <AnswerButton look="soft" {...state} onPress={nothingHappens}>
      {data.labels[0] ?? ''}
    </AnswerButton>
    <AnswerButton look="outline" icon={X} {...state} onPress={nothingHappens}>
      Deny
    </AnswerButton>
    <AnswerButton look="plain" {...state} onPress={nothingHappens}>
      Change it…
    </AnswerButton>
  </XStack>
);

function QuietButtons({ data }: ShownProps) {
  const [first = ''] = data.labels;
  return (
    <YStack gap="$4">
      <State name="at rest, and touched">
        <InLine>
          {data.labels.map((label, index) => (
            <QuietButton key={index} icon={Pencil} onPress={nothingHappens}>
              {label}
            </QuietButton>
          ))}
          <QuietButton forceStyle="hover" icon={Pencil} onPress={nothingHappens}>
            {first}
          </QuietButton>
        </InLine>
      </State>
      <State name="only a picture, and a long line">
        <InLine>
          <QuietButton icon={Pencil} aria-label="Edit quietly" onPress={nothingHappens} />
          <QuietButton long icon={Monitor} onPress={nothingHappens}>
            {data.line}
          </QuietButton>
        </InLine>
      </State>
    </YStack>
  );
}

const quietly = (disabled: boolean): readonly QuietAction[] => [
  { name: 'fork', words: 'Fork', icon: GitFork, disabled, run: nothingHappens },
  { name: 'rewind', words: 'Rewind', icon: Undo2, disabled, run: nothingHappens },
  { name: 'quote', words: 'Quote', icon: Quote, inMenu: true, disabled, run: nothingHappens },
];

const RowsOfActions = ({ data }: ShownProps) => (
  <YStack gap="$4">
    <QuietActions more="More for the answer" actions={quietly(false)}>
      <QuietCopy label="Copy the answer" text={data.line} />
    </QuietActions>
    <View maxW="$width.short">
      <QuietActions more="More where it is narrow" actions={quietly(false)}>
        <QuietCopy label="Copy the narrow one" text={data.line} />
      </QuietActions>
    </View>
    <QuietActions
      more="More with these names"
      actions={data.labels.map((words, index) => ({
        name: String(index),
        words,
        icon: Pencil,
        run: nothingHappens,
      }))}
    />
  </YStack>
);

export const quiet = {
  AnswerButton: {
    Shown: Answers,
    states: {
      disabled: ({ data }) => <Answers disabled data={data} />,
      busy: ({ data }) => <Answers busy data={data} />,
      error: 'what failed is said above the answers',
      empty: 'an answer always has words',
    },
  },
  QuietButton: {
    Shown: QuietButtons,
    states: {
      disabled: ({ data }) => (
        <QuietButton disabled icon={Pencil}>
          {data.labels[0] ?? ''}
        </QuietButton>
      ),
      busy: ({ data }) => (
        <QuietButton busy icon={Pencil}>
          {data.labels[0] ?? ''}
        </QuietButton>
      ),
      error: 'what failed is said beside the button',
      empty: 'without words it has a name for screen readers',
    },
  },
  QuietActions: {
    Shown: RowsOfActions,
    states: {
      disabled: () => <QuietActions more="More, not now" actions={quietly(true)} />,
      busy: 'what takes time opens a sheet, and its button waits',
      error: 'copying says it in its place, and a sheet says what else failed',
      empty: 'its page leaves it out when nothing can be done',
    },
  },
} satisfies SomeExamples<'buttons'>;
