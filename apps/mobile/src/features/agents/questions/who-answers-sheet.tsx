import { BottomSheet, Reveal, Section } from '@tsynapse/ui';
import type { SheetDefinition } from 'react-native-actions-sheet';
import { Text, YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { useHub } from '@/hub/hub-session';
import { openSheet } from '@/sheets/open-sheet';

import { effortsFor } from '../efforts';
import { ChoiceRow } from '../start/choice-row';
import { EffortChoice } from '../start/effort-choice';
import { ModelChoice } from '../start/model-choice';
import { PlainText } from '../text/plain-text-view';
import { useComputers } from '../use-computers';
import { useProviderAt } from '../use-providers';

import { useAnswererStore, type Answerer } from './answerer-store';
import { useAnswerer, useQuestionChoices } from './question-queries';
import { effortFor, isSamePlace, obstacleLine, placeName, whyThisPlace } from './question-words';

const sheetId = 'who-answers-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'who-answers-sheet': SheetDefinition;
  }
}

export function openWhoAnswers() {
  void openSheet(sheetId);
}

type HowProps = { readonly chosen: Answerer; readonly onChange: (answerer: Answerer) => void };

function HowItAnswers({ chosen, onChange }: HowProps) {
  const provider = useProviderAt(chosen);
  return (
    <YStack gap="$4">
      <ModelChoice
        models={provider?.models ?? []}
        model={chosen.model}
        onChange={(model) => onChange({ ...chosen, model })}
      />
      <EffortChoice
        efforts={provider ? effortsFor(provider, chosen.model) : []}
        effort={effortFor(chosen, provider)}
        inGap="$4"
        onChange={(effort) => onChange({ ...chosen, effort })}
        canBeDefault={false}
      />
    </YStack>
  );
}

function WhoForm() {
  const { hubUrl } = useHub();
  const { nameOf } = useComputers();
  const choose = useAnswererStore((state) => state.choose);
  const chosen = useAnswerer();
  const { data } = useQuestionChoices();
  const { items = [], obstacles = [] } = data ?? {};
  const isGone = chosen !== undefined && !items.some((item) => isSamePlace(item, chosen));
  const places = [
    ...items.map((item) => ({
      nodeId: item.nodeId,
      provider: item.provider,
      why: whyThisPlace(item),
    })),
    ...(isGone
      ? [{ ...chosen, why: 'Cannot answer now. Until it can, the best other one does.' }]
      : []),
  ]
    .map((place) => ({ ...place, name: placeName(place, nameOf) }))
    .sort((one, other) => one.name.localeCompare(other.name));

  return (
    <SheetScroll>
      <YStack role="radiogroup" aria-label="Who answers" gap="$1">
        <ChoiceRow
          kind="radio"
          label="Whoever has the most room"
          explanation="tsynapse looks again for each question."
          chosen={chosen === undefined}
          onPress={() => choose(hubUrl, undefined)}
        />
        {places.map(({ nodeId, provider, name, why }) => (
          <ChoiceRow
            key={`${nodeId} ${provider}`}
            kind="radio"
            label={name}
            explanation={why}
            chosen={chosen !== undefined && isSamePlace({ nodeId, provider }, chosen)}
            onPress={() => {
              if (chosen && isSamePlace({ nodeId, provider }, chosen)) return;
              choose(hubUrl, { nodeId, provider, model: '', effort: '' });
            }}
          />
        ))}
      </YStack>
      <Reveal open={chosen !== undefined} inGap="$4">
        {chosen ? (
          <HowItAnswers
            key={`${chosen.nodeId} ${chosen.provider}`}
            chosen={chosen}
            onChange={(answerer) => choose(hubUrl, answerer)}
          />
        ) : null}
      </Reveal>
      {obstacles.length > 0 ? (
        <Section label="Cannot answer now">
          <YStack gap="$2">
            {obstacles.map((obstacle) => (
              <PlainText
                key={`${obstacle.nodeId} ${obstacle.provider}`}
                fontSize="$2"
                color="$textMuted"
              >
                {obstacleLine(obstacle, nameOf)}
              </PlainText>
            ))}
          </YStack>
        </Section>
      ) : null}
      <Text fontSize="$2" color="$textMuted">
        Your question goes to the company of the agent: Anthropic for Claude Code, OpenAI for Codex.
        The agent asks you before it changes anything.
      </Text>
    </SheetScroll>
  );
}

export function WhoAnswersSheet() {
  return (
    <BottomSheet id={sheetId} title="Who answers">
      <WhoForm />
    </BottomSheet>
  );
}
