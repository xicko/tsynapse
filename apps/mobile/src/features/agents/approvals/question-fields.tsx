import type { AgentQuestion } from '@tsynapse/api';
import { ChevronDown, ChevronUp } from '@tamagui/lucide-icons';
import { Group, Reveal, Row } from '@tsynapse/ui';
import { Text, YStack } from 'tamagui';

import { MultilineField } from '../multiline-field';
import { ChoiceRow } from '../start/choice-row';
import { revealHidden } from '../text/plain-text';
import { PlainText } from '../text/plain-text-view';

import { withChoice, withWords, wordsLimit, type Given } from './answers';

const ownWords = 'In your own words';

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
      label={`Your answer to: ${revealHidden(question.text)}`}
      labelShown={false}
      placeholder={isOnly ? 'Your answer' : ownWords}
      value={given.words}
      onChangeText={(words) => onChange({ ...given, words })}
      onSubmit={onSubmit}
      autoFocus={!isOnly}
      maxLength={wordsLimit}
      minH={72}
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
  const Chevron = given.usesWords ? ChevronUp : ChevronDown;
  return (
    <YStack>
      <Group>
        {question.choices.map(({ label, description = '' }, choice) => (
          <Row
            key={choice}
            title={revealHidden(label)}
            detail={revealHidden(description)}
            busy={sending === choice}
            disabled={disabled && sending !== choice}
            onPress={() => onTake(choice)}
          />
        ))}
        <Row
          title={ownWords}
          trailing={<Chevron size={18} color="$textFaint" />}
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
  const kind = multiple ? 'checkbox' : 'radio';
  if (choices.length === 0) return <WordsField {...fields} />;
  return (
    <YStack gap="$1">
      {multiple ? (
        <Text fontSize="$2" color="$textMuted">
          You can take several.
        </Text>
      ) : null}
      <YStack
        role={multiple ? 'group' : 'radiogroup'}
        aria-label={revealHidden(question.text)}
        mx="$-2"
      >
        {choices.map(({ label, description }, choice) => (
          <ChoiceRow
            key={choice}
            kind={kind}
            label={label}
            {...(description ? { explanation: revealHidden(description) } : {})}
            chosen={given.choices.includes(choice)}
            onPress={() => onChange(withChoice(question, given, choice))}
          />
        ))}
        <ChoiceRow
          kind={kind}
          label={ownWords}
          chosen={given.usesWords}
          onPress={() => onChange(withWords(question, given))}
        />
      </YStack>
      <Reveal open={given.usesWords}>
        <WordsField {...fields} />
      </Reveal>
    </YStack>
  );
}
