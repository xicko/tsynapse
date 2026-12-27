import { t } from '@lingui/core/macro';
import type { AgentQuestionChoiceList } from '@tsynapse/api';
import { BottomSheet, Reveal, Section, Text } from '@tsynapse/ui';
import { ChoiceList } from '@tsynapse/ui/choices/choice-list';
import type { SheetDefinition } from '@tsynapse/ui/sheets';
import { YStack } from 'tamagui';

import { PlainText } from '@/components/plain-text-view';
import { useHub } from '@/hub/hub-session';
import { QueryView } from '@/queries/query-view';
import { openSheet } from '@/sheets/open-sheet';

import { effortsFor } from '../efforts';
import { EffortChoice } from '../start/effort-choice';
import { ModelChoice } from '../start/model-choice';
import { useComputers } from '../use-computers';
import { useProviderAt } from '../use-providers';

import { useAnswererStore, type Answerer } from './answerer-store';
import { useAnswerer, useQuestionChoices } from './question-queries';
import { effortFor, isSamePlace, obstacleLine, placeName, whyThisPlace } from './question-words';

const sheetId = 'who-answers-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'who-answers-sheet': SheetDefinition;
  }
}

export function openWhoAnswers() {
  void openSheet(sheetId);
}

type PlaceKey = { readonly nodeId: string; readonly provider?: string | undefined };

const keyOf = ({ nodeId, provider = '' }: PlaceKey) => `${nodeId} ${provider}`;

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

function WhoForm({ items, obstacles }: AgentQuestionChoiceList) {
  const { hubUrl } = useHub();
  const { nameOf } = useComputers();
  const choose = useAnswererStore((state) => state.choose);
  const chosen = useAnswerer();
  const isGone = chosen !== undefined && !items.some((item) => isSamePlace(item, chosen));
  const places = [
    ...items.map((item) => ({
      nodeId: item.nodeId,
      provider: item.provider,
      why: whyThisPlace(item),
    })),
    ...(isGone
      ? [{ ...chosen, why: t`Cannot answer now. Until it can, the best other one does.` }]
      : []),
  ]
    .map((place) => ({ ...place, name: placeName(place, nameOf) }))
    .sort((one, other) => one.name.localeCompare(other.name));

  return (
    <>
      <ChoiceList
        label={t`Who answers`}
        choices={[
          {
            value: undefined,
            label: t`Whoever has the most usage left`,
            explanation: t`tsynapse looks again for each question.`,
          },
          ...places.map((place) => ({
            value: keyOf(place),
            label: place.name,
            explanation: place.why,
          })),
        ]}
        selected={chosen && keyOf(chosen)}
        onSelect={(key) => {
          const place = places.find((one) => keyOf(one) === key);
          choose(
            hubUrl,
            place && { nodeId: place.nodeId, provider: place.provider, model: '', effort: '' },
          );
        }}
      />
      <Reveal open={chosen !== undefined} inGap="$4">
        {chosen ? (
          <HowItAnswers
            key={keyOf(chosen)}
            chosen={chosen}
            onChange={(answerer) => choose(hubUrl, answerer)}
          />
        ) : null}
      </Reveal>
      {obstacles.length > 0 ? (
        <Section label={t`Cannot answer now`}>
          <YStack gap="$2">
            {obstacles.map((obstacle) => (
              <PlainText key={keyOf(obstacle)} fontSize="$2" color="$textMuted">
                {obstacleLine(obstacle, nameOf)}
              </PlainText>
            ))}
          </YStack>
        </Section>
      ) : null}
      <Text fontSize="$2" color="$textMuted">
        {t`Your question goes to Anthropic (Claude Code) or OpenAI (Codex).`}
      </Text>
    </>
  );
}

export function WhoAnswersSheet() {
  return (
    <BottomSheet id={sheetId} title={t`Who answers`}>
      <QueryView
        query={useQuestionChoices()}
        fits="content"
        loading={t`Looking for who can answer…`}
        failed={t`Could not find out who can answer`}
      >
        {(choices) => <WhoForm {...choices} />}
      </QueryView>
    </BottomSheet>
  );
}
