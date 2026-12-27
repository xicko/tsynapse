import { t } from '@lingui/core/macro';
import type { AgentQuestion } from '@tsynapse/api';
import { Group, Reveal, Row, scale, Text, withoutPicture } from '@tsynapse/ui';
import { Checkbox } from '@tsynapse/ui/choices/checkbox';
import { ChoiceList } from '@tsynapse/ui/choices/choice-list';
import { FoldArrow } from '@tsynapse/ui/show/fold';
import { View, YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { PlainText } from '@/components/plain-text-view';

import { MultilineField } from '../multiline-field';

import { withChoice, withWords, wordsLimit, type Given } from './answers';

const ownWords = t`In your own words`;
const inWords = -1;

export function QuestionText({ question }: { readonly question: AgentQuestion }) {
  const { title, text } = question;
  return (
    <YStack gap="$1">
      {title ? (
        <PlainText fontSize="$2" fontWeight="600" color="$textMuted">
          {title}
        </PlainText>
      ) : null}
      <PlainText role="heading" fontSize="$5" fontWeight="600">
        {text}
      </PlainText>
    </YStack>
  );
}

type FieldsProps = {
  readonly question: AgentQuestion;
  readonly given: Given;
  readonly onChange: (given: Given) => void;
  readonly onSubmit: () => void;
};

function WordsField({ question, given, onChange, onSubmit }: FieldsProps) {
  const isOnly = question.choices.length === 0;
  return (
    <MultilineField
      label={t`Your answer to: ${{ question: revealHidden(question.text) }}`}
      labelShown={false}
      placeholder={isOnly ? t`Your answer` : ownWords}
      value={given.words}
      onChangeText={(words) => onChange({ ...given, words })}
      onSubmit={onSubmit}
      autoFocus={!isOnly}
      maxLength={wordsLimit}
      minH={scale.size[10]}
    />
  );
}

type OneTapProps = FieldsProps & {
  readonly sending: number | undefined;
  readonly disabled: boolean;
  readonly onTake: (choice: number) => void;
};

export function OneTapChoices({ sending, disabled, onTake, ...fields }: OneTapProps) {
  const { question, given, onChange } = fields;
  return (
    <YStack>
      <Group>
        {question.choices.map(({ label, description = '' }, choice) => (
          <Row
            key={choice}
            title={revealHidden(label)}
            detail={revealHidden(description)}
            icon={withoutPicture('an answer is only its words')}
            busy={sending === choice}
            disabled={disabled && sending !== choice}
            onPress={() => onTake(choice)}
          />
        ))}
        <Row
          title={ownWords}
          icon={withoutPicture('an answer is only its words')}
          expanded={given.usesWords}
          trailing={<FoldArrow open={given.usesWords} />}
          disabled={disabled}
          onPress={() => onChange({ ...given, usesWords: !given.usesWords })}
        />
      </Group>
      <Reveal open={given.usesWords}>
        <YStack pt="$2">
          <WordsField {...fields} />
        </YStack>
      </Reveal>
    </YStack>
  );
}

export function QuestionFields(fields: FieldsProps) {
  const { question, given, onChange } = fields;
  const { choices, multiple } = question;
  if (choices.length === 0) return <WordsField {...fields} />;
  const offered = [
    ...choices.map(({ label, description }, value) => ({
      value,
      label: revealHidden(label),
      explanation: description && revealHidden(description),
    })),
    { value: inWords, label: ownWords, explanation: undefined },
  ];
  const choose = (value: number) =>
    onChange(value === inWords ? withWords(question, given) : withChoice(question, given, value));
  return (
    <YStack gap="$1">
      {multiple ? (
        <Text fontSize="$2" color="$textMuted">
          {t`You can take several.`}
        </Text>
      ) : null}
      <View mx="$-2">
        {multiple ? (
          <YStack role="group" aria-label={revealHidden(question.text)}>
            {offered.map(({ value, ...words }) => (
              <Checkbox
                key={value}
                {...words}
                value={value === inWords ? given.usesWords : given.choices.includes(value)}
                onChange={() => choose(value)}
              />
            ))}
          </YStack>
        ) : (
          <ChoiceList
            label={revealHidden(question.text)}
            choices={offered}
            selected={given.usesWords ? inWords : given.choices[0]}
            onSelect={choose}
          />
        )}
      </View>
      <Reveal open={given.usesWords} inGap="$1">
        <WordsField {...fields} />
      </Reveal>
    </YStack>
  );
}
