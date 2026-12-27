import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { CalendarClock } from '@tamagui/lucide-icons';
import { Button, FieldNote, IconButton, Problem, Reveal, scale, Section, Text } from '@tsynapse/ui';
import { router, useIsFocused } from 'expo-router';
import { useState } from 'react';
import { ScrollView } from 'react-native';
import { View, XStack, YStack } from 'tamagui';

import { Notice } from '@/components/notice';
import { columnStyle, pageEdge, spaceBelow } from '@/components/page-column';
import { useStillShown } from '@/components/use-still-shown';
import { useDraft } from '@/drafts/use-draft';
import { explains } from '@/explained/explained-sheet';
import { WakingNote } from '@/features/devices/waking/waking-note';
import { HowToOffer } from '@/features/nodes/unusable-computer';
import { failureMessage, fieldErrors } from '@/hub/failure';
import { useHub } from '@/hub/hub-session';
import { wasRefused } from '@/hub/refused';
import { showFailure } from '@/hub/show-failure';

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
import { useRecentSessions } from '../overview/overview-queries';
import { SuggestionsBelow } from '../suggestions/suggestion-list';
import { useSuggestions } from '../suggestions/use-suggestions';
import { MicrophoneButton } from '../voice/microphone-button';
import { offersVoice, useVoice } from '../voice/use-voice';
import { WithVoice } from '../voice/voice-strip';

import {
  choicesOf,
  stillPossible,
  targetLimit,
  targetsOf,
  withoutChoice,
  type ComputerChoice,
} from './choices';
import { useLastStartStore, type LastStart } from './last-start-store';
import { LeadChoice, useLedProject } from './lead-choice';
import { asksForPlan, PlanChoice, planProblem } from './plan-choice';
import { PolicyChoice } from './policy-choice';
import { PolicyForAll } from './policy-for-all';
import { StartComputer } from './start-computer';
import { notOffered, type StartOption } from './start-options';
import {
  agentsOf,
  allowedPolicies,
  cannotBeAuto,
  chosenPolicy,
  isKeptByHub,
  policyToRemember,
  useStanding,
} from './standing-policy';
import { useStart } from './start-queries';
import { useStartLater } from './use-start-later';
import { StartResults } from './start-results';
import { startCaption, useWakeAndStart } from './use-wake-and-start';

const promptLimit = 100_000;

type StartFormProps = {
  readonly options: readonly StartOption[];
  readonly draftName: string;
  readonly prompt: string;
  readonly attached: readonly Attached[];
  readonly initial: LastStart;
  readonly once?: boolean | undefined;
};

function targetProblem(count: number): string | undefined {
  if (count === 0) return t`Pick a computer and a folder.`;
  if (count > targetLimit) return t`Pick at most ${targetLimit} folders at a time.`;
  return undefined;
}

function StartFailure({ error }: { readonly error: unknown }) {
  if (!error) return null;
  const refused = wasRefused(error);
  const fields = Object.entries(fieldErrors(error)).filter(([field]) => field !== 'prompt');
  return (
    <Notice
      tone="error"
      title={refused ? t`Nothing was started` : t`Not confirmed`}
      message={[
        failureMessage(error),
        ...fields.map(([field, message]) => `${field}: ${message}`),
        refused ? '' : t`Look at the list of agents before you start again.`,
      ]
        .filter(Boolean)
        .join('\n')}
    />
  );
}

export function StartForm({
  options,
  draftName,
  prompt,
  attached,
  initial,
  once = false,
}: StartFormProps) {
  const { hubUrl } = useHub();
  const remember = useLastStartStore((state) => state.remember);
  const sessions = useRecentSessions().data ?? [];
  const { text, setText, forgetIfStill, keyFor } = useDraft(draftName, prompt);
  const attachments = useAttachments(draftName, attached);
  const voice = useVoice(draftName, prompt);
  const shown = useStillShown();
  const start = useStart((started) => {
    forgetIfStill(started.prompt);
    attachments.forgetSent(started.attachments ?? []);
  });
  const [settings, setSettings] = useState(initial);
  const [tried, setTried] = useState(false);
  const [retrying, setRetrying] = useState(false);
  const [wantsLead, setWantsLead] = useState(false);
  const { planFirst: wantsPlan = false } = settings;
  const here = useIsFocused();
  const present = stillPossible(settings.choices, options);
  const known = useStanding(options, present);
  const noPlan = planProblem({
    policies: allowedPolicies(settings, known),
    options,
    choices: present,
    planFirst: wantsPlan,
  });
  const waking = useWakeAndStart({
    options,
    choices: settings.choices,
    asked: [text, settings.policy, known.mark, wantsPlan, attachments.ids],
    here,
    hindrance: noPlan && t`Plan first: ${noPlan}`,
    go: () => launch(),
  });
  const choices = stillPossible(settings.choices, options, waking.ids);
  const targets = targetsOf(choices);
  const led = useLedProject(targets);
  const asManager = wantsLead && led !== undefined;
  const standing = useStanding(options, choices);
  const policy = chosenPolicy(settings, standing);
  const planWish = {
    policies: allowedPolicies(settings, standing),
    options,
    choices,
    planFirst: wantsPlan,
  };
  const suggestions = useSuggestions(targets[0], draftName, prompt);
  const { field, takesKey, onLayout } = suggestions.forField;
  const blank = text.trim() === '' && attachments.isEmpty;
  const promptError = blank ? t`Write what the agent should do.` : undefined;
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

  const planFirst = asksForPlan(planWish);
  const how = {
    ...(policy ? { approvalPolicy: policy } : {}),
    ...(planFirst ? { planFirst } : {}),
  };
  const rememberIt = () => {
    if (once) return;
    remember(hubUrl, { ...policyToRemember(policy, standing), planFirst: wantsPlan, choices });
  };

  const launch = () => {
    if (waking.needed) {
      waking.begin();
      return;
    }
    const { ids } = attachments;
    const more = {
      ...how,
      ...(asManager ? { asManager } : {}),
      ...(ids.length > 0 ? { attachments: ids } : {}),
    };
    const order = {
      start: { prompt: text, targets, ...more },
      key: keyFor(text, JSON.stringify([policy, planFirst, asManager, targets, ...ids])),
    };
    void start.mutateOnce(order)?.then(
      ({ items }) => {
        if (!retrying) rememberIt();
        const [only] = items;
        if (shown.current && items.length === 1 && only && only.state !== 'failed') {
          router.replace(sessionHref(only.id));
        }
      },
      (error: unknown) => {
        if (isAttachmentGone(error)) attachments.uploadAll();
        if (!shown.current) showFailure(t`The agent did not start`, error);
      },
    );
  };

  const isBusy = start.isPending || waking.waiting;
  const submit = () => {
    setTried(true);
    if (!promptError && !targetError && attachments.isUploaded && !isBusy) launch();
  };

  const planIt = useStartLater({
    agent: { text, ...how },
    targets,
    hasFiles: !attachments.isEmpty,
    asManager,
    onPlanned: () => {
      forgetIfStill(text);
      rememberIt();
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
              <WithVoice voice={voice} below>
                <View onLayout={onLayout}>
                  <MultilineField
                    isDraft
                    label={t`What should it do?`}
                    value={text}
                    onChangeText={setText}
                    onSubmit={submit}
                    takesKey={takesKey}
                    error={tried ? (promptError ?? fieldErrors(start.error)['prompt']) : undefined}
                    maxLength={promptLimit}
                    minH={scale.size[12]}
                    {...(offersVoice
                      ? {
                          pr: scale.size.true,
                          corner: (
                            <MicrophoneButton voice={voice} label={t`Speak what it should do`} />
                          ),
                        }
                      : {})}
                    {...field}
                  />
                </View>
              </WithVoice>
              <AttachedStrip
                shown={attachments.shown}
                onRemove={attachments.remove}
                onTryAgain={attachments.tryAgain}
              />
              <XStack items="center" gap="$2">
                <AttachButton count={attachments.shown.length} onPicked={attachments.add} />
                <Text fontSize="$2" color="$textMuted">{t`Pictures and files`}</Text>
              </XStack>
              <FieldNote
                error={
                  tried && !attachments.isUploaded
                    ? t`It can start when everything above is uploaded.`
                    : undefined
                }
              />
            </YStack>
            <Section label={t`Where`}>
              <Reveal open={tried && targetError !== undefined} inGap="$2">
                <Problem>{targetError}</Problem>
              </Reveal>
              <YStack gap="$2">
                {options.map((option) => (
                  <StartComputer
                    key={option.node.id}
                    option={option}
                    sessions={sessions}
                    awaited={waking.ids.includes(option.node.id)}
                    here={here}
                    choice={choices[option.node.id]}
                    onChange={(choice) => choose(option.node.id, choice)}
                  />
                ))}
                <HowToOffer offers={options} notOffered={notOffered} />
              </YStack>
            </Section>
            <PolicyChoice
              policy={policy}
              onChange={choosePolicy}
              canDiffer={standing.policies.length > 1}
              folded
              problem={cannotBeAuto(policy, standing, options, choices)}
              onInfo={explains('rights')}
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
              {...planWish}
              awaited={waking.waiting}
              onChange={(planFirst) => setSettings((before) => ({ ...before, planFirst }))}
            />
            <LeadChoice project={led} leads={wantsLead} onChange={setWantsLead} />
          </YStack>
          <SuggestionsBelow suggestions={suggestions} fieldAt={pageEdge} />
        </ScrollView>
        <BottomBar>
          <StartFailure error={start.error} />
          <WakingNote waking={waking} />
          <XStack gap="$2" width="100%" maxW="$width.narrow" self="center">
            <IconButton
              label={t`Plan for later`}
              icon={CalendarClock}
              look="secondary"
              aria-haspopup="dialog"
              disabled={isBusy}
              onPress={planIt}
            />
            <Button look="primary" flex={1} busy={isBusy} onPress={submit}>
              {startCaption(waking, targets.length)}
            </Button>
          </XStack>
        </BottomBar>
      </PageWithBar>
    </AttachArea>
  );
}
