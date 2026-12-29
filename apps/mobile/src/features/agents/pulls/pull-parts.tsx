import { plural, t } from '@lingui/core/macro';
import type {
  AgentCheckRun,
  AgentPullRequestCommit,
  AgentPullRequestRemark,
  AgentWholePullRequest,
} from '@tsynapse/api';
import { Check, CircleDashed, MessageSquarePlus, Minus, X } from '@tamagui/lucide-icons';
import { Button, Card, Group, Reveal, Row, Section, SwitchRow, Text } from '@tsynapse/ui';
import { FirstRows } from '@tsynapse/ui/show/first-rows';
import { View, XStack, YStack } from 'tamagui';

import { revealHidden } from '@/components/plain-text';
import { shortTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { askToOpen } from '../text/answer/ask-to-open';
import { useComputers } from '../use-computers';

import { MarkedBody } from './marked-body';
import {
  useGitHubChanges,
  useGitHubRefusal,
  type LoadedPullRequest,
  type PullPlace,
} from './pull-changes';
import { openPullComment } from './pull-comment-sheet';
import { checksInOrder, isOpenCheck, remarkTitle } from './pull-words';

const fewCommits = 5;
const fewChecks = 3;

const checkSigns = {
  passed: { icon: Check, color: '$successText', text: t`Passed` },
  failed: { icon: X, color: '$dangerText', text: t`Failed` },
  running: { icon: CircleDashed, color: '$infoText', text: t`Runs` },
  skipped: { icon: Minus, color: '$textMuted', text: t`Left out` },
} as const;

function CheckRow({ run: { name, state, url } }: { readonly run: AgentCheckRun }) {
  const { icon: Icon, color, text } = checkSigns[state];
  return (
    <Row
      title={revealHidden(name)}
      detail={text}
      leading={
        <View shrink={0}>
          <Icon size="$icon.standard" color={color} />
        </View>
      }
      disabled={url === undefined}
      {...(url ? {} : { trailing: null })}
      onPress={() => void (url && askToOpen(url))}
    />
  );
}

const showPassed = (hidden: number) => t`Show ${hidden} more that did not fail`;

export function PullChecks({ runs }: Pick<AgentWholePullRequest, 'runs'>) {
  if (runs.length === 0) return null;
  const open = runs.filter(isOpenCheck).length;
  return (
    <Section label={t`Checks`}>
      <FirstRows
        items={checksInOrder(runs)}
        few={open || fewChecks}
        {...(open > 0 ? { more: showPassed } : {})}
      >
        {(run, index) => <CheckRow key={index} run={run} />}
      </FirstRows>
    </Section>
  );
}

type CommitRowProps = {
  readonly commit: AgentPullRequestCommit;
  readonly now: number;
  readonly url: string;
};

function CommitRow({ commit: { id, title, author, at }, now, url }: CommitRowProps) {
  return (
    <Row
      icon="commit"
      title={revealHidden(title)}
      titleLines={2}
      detail={[author, shortTime(at, now), id]
        .filter(Boolean)
        .map(String)
        .map(revealHidden)
        .join(' · ')}
      onPress={() => void askToOpen(`${url}/commits/${id}`)}
    />
  );
}

export function PullCommits({
  commits,
  commitsInAll,
  url,
}: Pick<AgentWholePullRequest, 'commits' | 'commitsInAll' | 'url'>) {
  const now = useNow();
  if (commits.length === 0) return null;
  return (
    <Section label={plural(commitsInAll, { one: 'One commit', other: '# commits, newest first' })}>
      <FirstRows
        items={[...commits].reverse()}
        few={fewCommits}
        more={(hidden) => t`Show ${hidden} older ones`}
      >
        {(commit) => <CommitRow key={commit.id} commit={commit} now={now} url={url} />}
      </FirstRows>
    </Section>
  );
}

function Remark({
  remark,
  now,
}: {
  readonly remark: AgentPullRequestRemark;
  readonly now: number;
}) {
  const { body, lines = 0, url, at } = remark;
  return (
    <Card>
      <XStack gap="$2" items="baseline">
        <Text flex={1} minW={0} fontSize="$3" fontWeight="600">
          {remarkTitle(remark)}
        </Text>
        <Text fontSize="$1" color="$textMuted">
          {shortTime(at, now)}
        </Text>
      </XStack>
      {body ? <MarkedBody>{body}</MarkedBody> : null}
      {lines > 0 && url ? (
        <Button look="outline" self="flex-start" onPress={() => void askToOpen(url)}>
          {plural(lines, {
            one: 'Read its comment on a line',
            other: 'Read its # comments on lines',
          })}
        </Button>
      ) : null}
    </Card>
  );
}

const saysSomething = ({ body, lines, review }: AgentPullRequestRemark): boolean =>
  Boolean(body) || Boolean(lines) || review !== 'commented';

function WriteComment({ place, pull }: PullCommentsProps) {
  const { nodeId } = place;
  const { mayChange, public: isPublic } = pull;
  const { nameOf, loading } = useComputers();
  const { askFirst, takeBack, isPending } = useGitHubChanges(place, mayChange);
  const refusal = useGitHubRefusal(mayChange);
  const write = async () => {
    if (await askFirst()) openPullComment({ ...place, isPublic });
  };
  if (refusal) {
    return (
      <Text fontSize="$2" color="$textMuted">
        {refusal}
      </Text>
    );
  }
  return (
    <YStack gap="$3">
      <Button
        look="outline"
        icon={MessageSquarePlus}
        self="flex-start"
        busy={isPending && !mayChange}
        disabled={loading}
        aria-haspopup="dialog"
        onPress={() => void write()}
      >
        {t`Write a comment…`}
      </Button>
      <Reveal open={mayChange} inGap="$3">
        <Group>
          <SwitchRow
            label={t`Comment and merge`}
            icon="write"
            hint={t`Through ${nameOf(nodeId)}, with its GitHub account`}
            value={mayChange}
            saving={isPending}
            onChange={takeBack}
          />
        </Group>
      </Reveal>
    </YStack>
  );
}

type PullCommentsProps = { readonly place: PullPlace; readonly pull: LoadedPullRequest };

export function PullComments({ place, pull }: PullCommentsProps) {
  const { comments, commentsInAll } = pull;
  const now = useNow();
  const shown = comments.filter(saysSomething);
  const older = commentsInAll - comments.length;
  return (
    <Section label={t`Comments`}>
      <YStack gap="$3">
        {older > 0 ? (
          <Text px="$1" fontSize="$2" color="$textMuted">
            {t`${older} older ones are only on GitHub.`}
          </Text>
        ) : null}
        {shown.map((remark, index) => (
          <Remark key={index} remark={remark} now={now} />
        ))}
        <WriteComment place={place} pull={pull} />
      </YStack>
    </Section>
  );
}
