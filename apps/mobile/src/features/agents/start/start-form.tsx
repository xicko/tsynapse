import type { AgentSession } from '@tsynapse/api';
import { CalendarClock } from '@tamagui/lucide-icons';
import { Button, FieldNote, Reveal, Section } from '@tsynapse/ui';
import { router } from 'expo-router';
import { useState } from 'react';
import { ScrollView } from 'react-native';
import { Text, View, XStack, YStack } from 'tamagui';

import { columnStyle, pageEdge, spaceBelow } from '@/components/page-column';
import { useDraft } from '@/drafts/use-draft';
import { failureMessage, fieldErrors } from '@/hub/failure';
import { useHub } from '@/hub/hub-session';

import { sessionHref } from '../agent-routes';
import { AttachArea } from '../attachments/attach-area';
import { AttachButton } from '../attachments/attach-button';
import { AttachedStrip } from '../attachments/attached-strip';
import { attachedFrom, type Attached } from '../attachments/attachment';
import { isAttachmentGone } from '../attachments/gone';
import { useAttachments } from '../attachments/use-attachments';
import { BottomBar, PageWithBar } from '../bottom-bar';
import { MultilineField } from '../multiline-field';
import type { ApprovalPolicy } from '../names';
import { Notice } from '../notice';
import { useRecentSessions } from '../overview/overview-queries';
import { wasRefused } from '../refused';
import { SuggestionsBelow } from '../suggestions/suggestion-list';
import { useSuggestions } from '../suggestions/use-suggestions';

import {
  choicesOf,
  stillPossible,
  targetLimit,
  targetsOf,
  withoutChoice,
  type ComputerChoice,
} from './choices';
import { ComputerCard } from './computer-card';
import { useLastStartStore, type LastStart } from './last-start-store';
import { canPlanFirst, PlanChoice } from './plan-choice';
import { PolicyChoice } from './policy-choice';
import { PolicyForAll } from './policy-for-all';
import { recentFolders } from './recent-folders';
import type { StartOption } from './start-options';
import {
  agentsOf,
  cannotBeAuto,
  chosenPolicy,
  isKeptByHub,
  policyToRemember,
  useStanding,
} from './standing-policy';
import { useStart } from './start-queries';
import { useStartLater } from './use-start-later';
import { StartResults } from './start-results';

const promptLimit = 100_000;

type StartFormProps = {
  readonly options: readonly StartOption[];
  readonly draftName: string;
  readonly prompt: string;
  readonly attached: readonly Attached[];
  readonly initial: LastStart;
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

export function StartForm({ options, draftName, prompt, attached, initial }: StartFormProps) {
  const { hubUrl } = useHub();
  const remember = useLastStartStore((state) => state.remember);
  const sessions = useRecentSessions().data ?? [];
  const { text, setText, forgetIfStill, keyFor } = useDraft(draftName, prompt);
  const attachments = useAttachments(draftName, attached);
  const start = useStart((started) => {
    forgetIfStill(started.prompt);
    attachments.forgetSent(started.attachments ?? []);
  });
  const [settings, setSettings] = useState(initial);
  const [tried, setTried] = useState(false);
  const [retrying, setRetrying] = useState(false);
  const { planFirst: wantsPlan = false } = settings;
  const choices = stillPossible(settings.choices, options);
  const targets = targetsOf(choices);
  const standing = useStanding(options, choices);
  const policy = chosenPolicy(settings, standing);
  const allowed = policy ? [policy] : standing.policies;
  const suggestions = useSuggestions(targets[0], draftName, prompt);
  const { field, takesKey, onLayout } = suggestions.forField;
  const blank = text.trim() === '' && attachments.isEmpty;
  const promptError = blank ? 'Write what the agent should do.' : undefined;
  const targetError = targetProblem(targets.length);

  const choose = (nodeId: string, choice: ComputerChoice | undefined) =>
    setSettings((before) => ({
      ...before,
      choices: choice
        ? { ...before.choices, [nodeId]: choice }
        : withoutChoice(before.choices, nodeId),
    }));

  const choosePolicy = (chosen: ApprovalPolicy | undefined) =>
    setSettings(({ planFirst = false, choices: before }) => ({
      ...(chosen ? { policy: chosen } : {}),
      planFirst,
      choices: before,
    }));

  const submit = () => {
    setTried(true);
    if (promptError || targetError || !attachments.isUploaded || start.isPending) return;
    const planFirst = wantsPlan && canPlanFirst(allowed, options);
    const { ids } = attachments;
    const more = {
      ...(policy ? { approvalPolicy: policy } : {}),
      ...(ids.length > 0 ? { attachments: ids } : {}),
      ...(planFirst ? { planFirst } : {}),
    };
    start.mutate(
      {
        start: { prompt: text, targets, ...more },
        key: keyFor(text, JSON.stringify([policy, planFirst, targets, ...ids])),
      },
      {
        onSuccess: ({ items }) => {
          if (!retrying) {
            const kept = policyToRemember(policy, standing);
            remember(hubUrl, { ...kept, planFirst: wantsPlan, choices });
          }
          const [only] = items;
          if (items.length === 1 && only && only.state !== 'failed') {
            router.replace(sessionHref(only.id));
          }
        },
        onError: (error) => isAttachmentGone(error) && attachments.uploadAll(),
      },
    );
  };

  const planIt = useStartLater({
    agent: {
      text,
      approvalPolicy: settings.policy,
      ...(wantsPlan && canPlanFirst(settings.policy, options) ? { planFirst: true } : {}),
    },
    targets,
    hasFiles: !attachments.isEmpty,
    onPlanned: () => {
      forgetIfStill(text);
      remember(hubUrl, { policy: settings.policy, planFirst: wantsPlan, choices });
    },
  });

  const tryAgain = (failed: readonly AgentSession[]) => {
    if (start.variables) setText(start.variables.start.prompt);
    attachments.replace(attachedFrom(failed[0]?.attachments ?? []));
    start.reset();
    setRetrying(true);
    setSettings((before) => ({ ...before, choices: choicesOf(failed) }));
  };

  if (start.data) return <StartResults sessions={start.data.items} onTryAgain={tryAgain} />;
  return (
    <AttachArea draftName={draftName} initial={attached}>
      <PageWithBar>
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
            <YStack gap="$2">
              <View onLayout={onLayout}>
                <MultilineField
                  label="What should it do?"
                  value={text}
                  onChangeText={setText}
                  onSubmit={submit}
                  takesKey={takesKey}
                  error={tried ? (promptError ?? fieldErrors(start.error)['prompt']) : undefined}
                  maxLength={promptLimit}
                  minH={120}
                  {...field}
                />
              </View>
              <AttachedStrip
                shown={attachments.shown}
                onRemove={attachments.remove}
                onTryAgain={attachments.tryAgain}
              />
              <XStack items="center" gap="$2">
                <AttachButton count={attachments.shown.length} onPicked={attachments.add} />
                <Text fontSize="$2" color="$textMuted">
                  Pictures and files
                </Text>
              </XStack>
              <FieldNote
                error={
                  tried && !attachments.isUploaded
                    ? 'It can start when everything above is uploaded.'
                    : undefined
                }
              />
            </YStack>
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
              policy={policy}
              onChange={choosePolicy}
              canDiffer={standing.policies.length > 1}
              folded
              problem={cannotBeAuto(policy, standing, options, choices)}
            >
              <Reveal open={policy !== undefined && isKeptByHub(standing)} inGap="$2">
                {policy ? (
                  <PolicyForAll
                    policy={policy}
                    agents={agentsOf(options, choices)}
                    settings={standing.settings}
                  />
                ) : null}
              </Reveal>
            </PolicyChoice>
            <PlanChoice
              policies={allowed}
              options={options}
              choices={choices}
              planFirst={wantsPlan}
              onChange={(planFirst) => setSettings((before) => ({ ...before, planFirst }))}
            />
          </YStack>
          <SuggestionsBelow suggestions={suggestions} fieldAt={pageEdge} />
        </ScrollView>
        <BottomBar>
          <StartFailure error={start.error} />
          <XStack gap="$2" width="100%" maxW={420} self="center">
            <Button
              aria-label="Plan for later"
              aria-haspopup="dialog"
              width={44}
              height={44}
              p={0}
              icon={CalendarClock}
              disabled={start.isPending}
              onPress={planIt}
            />
            <Button look="primary" flex={1} busy={start.isPending} onPress={submit}>
              {start.isPending ? 'Starting…' : startLabel(targets.length)}
            </Button>
          </XStack>
        </BottomBar>
      </PageWithBar>
    </AttachArea>
  );
}
