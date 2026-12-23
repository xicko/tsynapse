import type { AgentSession } from '@tsynapse/api';
import { Button, Reveal, Section } from '@tsynapse/ui';
import { router } from 'expo-router';
import { useState } from 'react';
import { ScrollView } from 'react-native';
import { Text, YStack } from 'tamagui';

import { columnStyle, pageEdge, spaceBelow } from '@/components/page-column';
import { useDraft } from '@/drafts/use-draft';
import { failureMessage, fieldErrors } from '@/hub/failure';
import { useHub } from '@/hub/hub-session';
import { KeyboardFrame } from '@/keyboard/keyboard-frame';

import { sessionHref } from '../agent-routes';
import { BottomBar } from '../bottom-bar';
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

type StartSettings = {
  readonly policy: ApprovalPolicy;
  readonly choices: Choices;
};

type StartFormProps = {
  readonly options: readonly StartOption[];
  readonly draftName: string;
  readonly prompt: string;
  readonly initial: StartSettings;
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

export function StartForm({ options, draftName, prompt, initial }: StartFormProps) {
  const { hubUrl } = useHub();
  const remember = useLastStartStore((state) => state.remember);
  const sessions = useRecentSessions().data ?? [];
  const { text, setText, forgetIfStill, keyFor } = useDraft(draftName, prompt);
  const start = useStart(forgetIfStill);
  const [settings, setSettings] = useState(initial);
  const [tried, setTried] = useState(false);
  const [retrying, setRetrying] = useState(false);
  const choices = stillPossible(settings.choices, options);
  const targets = targetsOf(choices);
  const promptError = text.trim() === '' ? 'Write what the agent should do.' : undefined;
  const targetError = targetProblem(targets.length);

  const choose = (nodeId: string, choice: ComputerChoice | undefined) =>
    setSettings((before) => ({
      ...before,
      choices: choice
        ? { ...before.choices, [nodeId]: choice }
        : withoutChoice(before.choices, nodeId),
    }));

  const submit = () => {
    setTried(true);
    if (promptError || targetError || start.isPending) return;
    const { policy } = settings;
    start.mutate(
      {
        start: { prompt: text, approvalPolicy: policy, targets },
        key: keyFor(text, JSON.stringify([policy, targets])),
      },
      {
        onSuccess: ({ items }) => {
          if (!retrying) remember(hubUrl, { policy, choices });
          const [only] = items;
          if (items.length === 1 && only && only.state !== 'failed') {
            router.replace(sessionHref(only.id));
          }
        },
      },
    );
  };

  const tryAgain = (failed: readonly AgentSession[]) => {
    if (start.variables) setText(start.variables.start.prompt);
    start.reset();
    setRetrying(true);
    setSettings((before) => ({ ...before, choices: choicesOf(failed) }));
  };

  if (start.data) return <StartResults sessions={start.data.items} onTryAgain={tryAgain} />;
  return (
    <KeyboardFrame>
      <ScrollView
        testID="start-form"
        keyboardShouldPersistTaps="handled"
        contentContainerStyle={{
          ...columnStyle('text'),
          paddingTop: pageEdge,
          paddingBottom: spaceBelow,
        }}
      >
        <YStack gap="$4">
          <MultilineField
            label="What should it do?"
            value={text}
            onChangeText={setText}
            onSubmit={submit}
            error={tried ? (promptError ?? fieldErrors(start.error)['prompt']) : undefined}
            maxLength={promptLimit}
            rows={5}
            minH={120}
          />
          <Section label="Where">
            <Reveal open={tried && targetError !== undefined} inGap="$2">
              <Text role="alert" fontSize="$2" color="$dangerText">
                {targetError}
              </Text>
            </Reveal>
            <YStack gap="$2">
              {options.map((option) => (
                <ComputerCard
                  key={option.node.id}
                  option={option}
                  recent={recentFolders(sessions, option.node.id)}
                  choice={choices[option.node.id]}
                  onChange={(choice) => choose(option.node.id, choice)}
                />
              ))}
            </YStack>
          </Section>
          <PolicyChoice
            policy={settings.policy}
            onChange={(policy) => setSettings((before) => ({ ...before, policy }))}
          />
        </YStack>
      </ScrollView>
      <BottomBar>
        <StartFailure error={start.error} />
        <Button
          look="primary"
          width="100%"
          maxW={420}
          self="center"
          busy={start.isPending}
          onPress={submit}
        >
          {start.isPending ? 'Starting…' : startLabel(targets.length)}
        </Button>
      </BottomBar>
    </KeyboardFrame>
  );
}
