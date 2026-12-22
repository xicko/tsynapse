import type { AgentSession } from '@tsynapse/api';
import { Section } from '@tsynapse/ui';
import { router } from 'expo-router';
import { useState } from 'react';
import { ScrollView } from 'react-native';
import { KeyboardAvoidingView } from 'react-native-keyboard-controller';
import { Button, Spinner, Text, YStack } from 'tamagui';

import { failureMessage, fieldErrors } from '@/hub/failure';
import { useHub } from '@/hub/hub-session';

import { sessionHref } from '../agent-routes';
import { BottomBar, readingWidth } from '../bottom-bar';
import { MultilineField } from '../multiline-field';
import type { ApprovalPolicy } from '../names';
import { Notice } from '../notice';
import { useRecentSessions } from '../overview/overview-queries';
import { wasRefused } from '../refused';

import {
  choicesOf,
  stillPossible,
  targetLimit,
  targetsOf,
  withoutChoice,
  type Choices,
  type ComputerChoice,
} from './choices';
import { ComputerCard } from './computer-card';
import { useLastStartStore } from './last-start-store';
import { PolicyChoice } from './policy-choice';
import { recentFolders } from './recent-folders';
import type { StartOption } from './start-options';
import { useStart } from './start-queries';
import { StartResults } from './start-results';

const promptLimit = 100_000;

export type StartDraft = {
  readonly prompt: string;
  readonly policy: ApprovalPolicy;
  readonly choices: Choices;
};

type StartFormProps = {
  readonly options: readonly StartOption[];
  readonly initial: StartDraft;
};

function targetProblem(count: number): string | undefined {
  if (count === 0) return 'Pick a computer and a folder.';
  if (count > targetLimit) return `Pick at most ${targetLimit} folders at a time.`;
  return undefined;
}

function StartFailure({ error }: { readonly error: unknown }) {
  if (!error) return null;
  const refused = wasRefused(error);
  const fields = Object.entries(fieldErrors(error)).filter(([field]) => field !== 'prompt');
  return (
    <Notice
      tone="error"
      title={refused ? 'Nothing was started' : 'Not confirmed'}
      message={[
        failureMessage(error),
        ...fields.map(([field, message]) => `${field}: ${message}`),
        refused ? '' : 'Look at the list of agents before you start again.',
      ]
        .filter(Boolean)
        .join('\n')}
    />
  );
}

function startLabel(count: number): string {
  return count > 1 ? `Start ${count} agents` : 'Start';
}

export function StartForm({ options, initial }: StartFormProps) {
  const { hubUrl } = useHub();
  const remember = useLastStartStore((state) => state.remember);
  const sessions = useRecentSessions().data ?? [];
  const start = useStart();
  const [draft, setDraft] = useState(initial);
  const [tried, setTried] = useState(false);
  const [retrying, setRetrying] = useState(false);
  const targets = targetsOf(draft.choices, options);
  const promptError = draft.prompt.trim() === '' ? 'Write what the agent should do.' : undefined;
  const targetError = targetProblem(targets.length);

  const choose = (nodeId: string, choice: ComputerChoice | undefined) =>
    setDraft((before) => ({
      ...before,
      choices: choice
        ? { ...before.choices, [nodeId]: choice }
        : withoutChoice(before.choices, nodeId),
    }));

  const submit = () => {
    setTried(true);
    if (promptError || targetError || start.isPending) return;
    const { prompt, policy, choices } = draft;
    start.mutate(
      { prompt, approvalPolicy: policy, targets },
      {
        onSuccess: ({ items }) => {
          if (!retrying) remember(hubUrl, { policy, choices: stillPossible(choices, options) });
          const [only] = items;
          if (items.length === 1 && only && only.state !== 'failed') {
            router.replace(sessionHref(only.id));
          }
        },
      },
    );
  };

  const tryAgain = (failed: readonly AgentSession[]) => {
    start.reset();
    setRetrying(true);
    setDraft((before) => ({ ...before, choices: choicesOf(failed) }));
  };

  if (start.data) return <StartResults sessions={start.data.items} onTryAgain={tryAgain} />;
  return (
    <KeyboardAvoidingView behavior="padding" automaticOffset style={{ flex: 1 }}>
      <ScrollView
        testID="start-form"
        keyboardShouldPersistTaps="handled"
        contentContainerStyle={{
          padding: 16,
          width: '100%',
          maxWidth: readingWidth,
          alignSelf: 'center',
        }}
      >
        <YStack gap="$4">
          <MultilineField
            label="What should it do?"
            value={draft.prompt}
            onChangeText={(prompt) => setDraft((before) => ({ ...before, prompt }))}
            onSubmit={submit}
            error={tried ? (promptError ?? fieldErrors(start.error)['prompt']) : undefined}
            maxLength={promptLimit}
            rows={5}
            minH={120}
          />
          <Section label="Where">
            {tried && targetError ? (
              <Text role="alert" fontSize="$2" color="$red10">
                {targetError}
              </Text>
            ) : null}
            <YStack gap="$2">
              {options.map((option) => (
                <ComputerCard
                  key={option.node.id}
                  option={option}
                  recent={recentFolders(sessions, option.node.id)}
                  choice={draft.choices[option.node.id]}
                  onChange={(choice) => choose(option.node.id, choice)}
                />
              ))}
            </YStack>
          </Section>
          <PolicyChoice
            policy={draft.policy}
            onChange={(policy) => setDraft((before) => ({ ...before, policy }))}
          />
        </YStack>
      </ScrollView>
      <BottomBar>
        <StartFailure error={start.error} />
        <Button
          themeInverse
          width="100%"
          maxW={420}
          self="center"
          icon={start.isPending ? <Spinner color="$color" /> : undefined}
          disabled={start.isPending}
          aria-disabled={start.isPending}
          aria-busy={start.isPending}
          onPress={submit}
        >
          {start.isPending ? 'Starting…' : startLabel(targets.length)}
        </Button>
      </BottomBar>
    </KeyboardAvoidingView>
  );
}
