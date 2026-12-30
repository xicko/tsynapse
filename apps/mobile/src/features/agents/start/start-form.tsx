import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { CalendarClock } from '@tamagui/lucide-icons';
import { Button, IconButton, Problem, Reveal, Section } from '@tsynapse/ui';
import { router, useIsFocused } from 'expo-router';
import { useState } from 'react';
import { ScrollView } from 'react-native';
import { XStack, YStack } from 'tamagui';

import { columnStyle, pageEdge, spaceBelow } from '@/components/page-column';
import { useStillShown } from '@/components/use-still-shown';
import { useDraft } from '@/drafts/use-draft';
import { explains } from '@/explained/explained-sheet';
import { WakingNote } from '@/features/devices/waking/waking-note';
import { HowToOffer } from '@/features/nodes/unusable-computer';
import { fieldErrors } from '@/hub/failure';
import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { useItemsOf } from '@/queries/items-of';

import { sessionHref } from '../agent-routes';
import { AllowanceChoice } from '../allowance/allowance-choice';
import { asBody, noAllowance } from '../allowance/allowance-words';
import { AttachArea } from '../attachments/attach-area';
import { attachedFrom, type Attached } from '../attachments/attachment';
import { isAttachmentGone } from '../attachments/gone';
import { useAttachments } from '../attachments/use-attachments';
import { BottomBar, PageWithBar } from '../bottom-bar';
import { useRecentSessions } from '../overview/overview-queries';
import { SuggestionsBelow } from '../suggestions/suggestion-list';
import { useSuggestions } from '../suggestions/use-suggestions';
import { useVoice } from '../voice/use-voice';

import { choicesOf, stillPossible, targetLimit, targetsOf } from './choices';
import { useLastStartStore, type LastStart } from './last-start-store';
import { useNewFolders } from './folder-queries';
import { LeadChoice, useLedProject } from './lead-choice';
import { asksForPlan, PlanChoice, planProblem } from './plan-choice';
import { PolicyChoice } from './policy-choice';
import { PolicyForAll } from './policy-for-all';
import { StartComputer } from './start-computer';
import { StartFailure } from './start-failure';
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
import { StartResults } from './start-results';
import { TaskField } from './task-field';
import { TemplateChoice } from './templates/template-choice';
import { useTemplate } from './templates/use-template';
import { useStartLater } from './use-start-later';
import { useStartSettings } from './use-start-settings';
import { startCaption, useWakeAndStart } from './use-wake-and-start';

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
  const sessions = useItemsOf(useRecentSessions(), t`recent agents`);
  const made = useItemsOf(useNewFolders(), t`projects`);
  const { text, setText, forgetIfStill, keyFor } = useDraft(draftName, prompt);
  const attachments = useAttachments(draftName, attached);
  const voice = useVoice(draftName, prompt);
  const shown = useStillShown();
  const start = useStart((started) => {
    forgetIfStill(started.prompt);
    attachments.forgetSent(started.attachments ?? []);
  });
  const { settings, replaceAll, choose, chooseAll, choosePolicy, wishForPlan } =
    useStartSettings(initial);
  const template = useTemplate({ text, setText, settings, replaceAll });
  const [tried, setTried] = useState(false);
  const [retrying, setRetrying] = useState(false);
  const [wantsLead, setWantsLead] = useState(false);
  const [allowed, setAllowed] = useState(noAllowance);
  const allowance = asBody(allowed);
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
  const blank = text.trim() === '' && attachments.isEmpty;
  const promptError = blank ? t`Write what the agent should do.` : undefined;
  const targetError = targetProblem(targets.length);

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
      ...(allowance ? { allowance } : {}),
      ...(ids.length > 0 ? { attachments: ids } : {}),
    };
    const order = {
      start: { prompt: text, targets, ...more },
      key: keyFor(text, JSON.stringify([policy, planFirst, asManager, targets, ...ids, allowance])),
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
    hasAllowance: allowance !== undefined,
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
    chooseAll(choicesOf(failed));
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
            <YStack>
              <TemplateChoice
                template={template}
                options={options}
                wanted={settings.choices}
                possible={choices}
              />
              <TaskField
                text={text}
                voice={voice}
                attachments={attachments}
                suggestions={suggestions}
                error={tried ? (promptError ?? fieldErrors(start.error)['prompt']) : undefined}
                tried={tried}
                onChange={setText}
                onSubmit={submit}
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
                    made={made}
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
            <PlanChoice {...planWish} awaited={waking.waiting} onChange={wishForPlan} />
            <AllowanceChoice allowance={allowed} before={noAllowance} onChange={setAllowed} />
            <LeadChoice project={led} leads={wantsLead} onChange={setWantsLead} />
            {template.known ? (
              <XStack>
                <Button
                  look="outline"
                  onPress={() =>
                    template.save({
                      how,
                      choices,
                      leavesOut: !attachments.isEmpty || asManager || allowance !== undefined,
                    })
                  }
                >
                  {t`Save as template`}
                </Button>
              </XStack>
            ) : null}
          </YStack>
          <SuggestionsBelow suggestions={suggestions} fieldAt={pageEdge} />
        </ScrollView>
        <BottomBar>
          <StartFailure error={start.error} />
          <WakingNote waking={waking} />
          <XStack gap="$2">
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
