import { codeStyle, oneOff, Text, TextPart } from '@tsynapse/ui';
import { memo, useMemo, useState } from 'react';
import { Platform } from 'react-native';
import { Link } from '@tsynapse/ui/show/link';

import { agreesToOpen } from '@/components/open-link';
import { revealHidden } from '@/components/plain-text';
import { openDevice } from '@/features/devices/open-device';

import { useNamedDevice } from '../../computers/named-device';
import { usePages } from '../../pages/pages-of';
import { namesAnother, siteAt, type SiteAddress } from '../../sites/site-address';
import { useOpenSite } from '../../sites/site-queries';
import type { Alignment } from '../markdown/blocks';
import { parseInline } from '../markdown/inline';
import { hostOf } from '../markdown/link-targets';

import { askToOpen } from './ask-to-open';
import { runGroups, type Run, type RunGroup } from './runs';
import { SoftEdge } from './soft-edge';
import { useTextSize, type InlineSize } from './text-sizes';

const roundCode = oneOff(5, 'the corners of code in a line of text');
const aroundCode =
  Platform.OS === 'web' ? { paddingHorizontal: roundCode, borderRadius: roundCode } : {};

type Weight = '400' | '600' | '700';

type RunTextProps = {
  readonly run: Run;
  readonly size: InlineSize;
  readonly weight: Weight;
  readonly isLink: boolean;
};

function lineOf(isLink: boolean, isDeleted = false) {
  if (isLink) return isDeleted ? 'underline line-through' : 'underline';
  return isDeleted ? 'line-through' : 'none';
}

function RunText({ run, size, weight, isLink }: RunTextProps) {
  const { text, isCode, isStrong, isEmphasis, isDeleted } = run;
  const { code } = useTextSize(size);
  const shown = revealHidden(text);
  if (!isCode && !isStrong && !isEmphasis && !isDeleted && !isLink) return shown;
  return (
    <TextPart
      color={isLink ? '$accentText' : '$color'}
      fontWeight={isStrong ? '700' : weight}
      fontStyle={isEmphasis ? 'italic' : 'normal'}
      textDecorationLine={lineOf(isLink, isDeleted)}
      {...(isCode
        ? { style: { ...codeStyle, ...aroundCode }, fontSize: code, bg: '$washStrong' }
        : {})}
    >
      {shown}
    </TextPart>
  );
}

type GroupProps = Omit<RunTextProps, 'run' | 'isLink'> & { readonly group: RunGroup };

function Runs({ group, isLink, ...look }: GroupProps & Pick<RunTextProps, 'isLink'>) {
  return group.runs.map((run, at) => <RunText key={at} run={run} isLink={isLink} {...look} />);
}

function DeviceText({ name, ...group }: GroupProps & { readonly name: string }) {
  const device = useNamedDevice(name);
  if (!device) return <Runs isLink={false} {...group} />;
  return (
    <Link inText onPress={() => openDevice(device)}>
      <Runs isLink {...group} />
    </Link>
  );
}

function PageText({ address, ...group }: GroupProps & { readonly address: string }) {
  const pages = usePages();
  if (pages) {
    return (
      <Link inText onPress={() => pages.openAt(address)}>
        <Runs isLink {...group} />
      </Link>
    );
  }
  const isWritten = group.group.runs.some(({ text }) => text.includes(address));
  return (
    <>
      <Runs isLink={false} {...group} />
      {isWritten ? null : revealHidden(` (${address})`)}
    </>
  );
}

type SiteLinkProps = GroupProps & {
  readonly target: string;
  readonly site: SiteAddress;
  readonly sessionId: string;
};

function SiteLink({ target, site, sessionId, ...group }: SiteLinkProps) {
  const { mutate } = useOpenSite(sessionId, site.port);
  const text = group.group.runs.map((run) => run.text).join('');
  const open = async () => {
    if (!namesAnother(text, site) || (await agreesToOpen(target, hostOf(target))))
      mutate(site.path);
  };
  return (
    <Link inText onPress={() => void open()}>
      <Runs isLink {...group} />
    </Link>
  );
}

function AddressText({ target, ...group }: GroupProps & { readonly target: string }) {
  const pages = usePages();
  const site = siteAt(target);
  if (pages && site) {
    return <SiteLink target={target} site={site} sessionId={pages.sessionId} {...group} />;
  }
  return (
    <Link inText onPress={() => void askToOpen(target)}>
      <Runs isLink {...group} />
    </Link>
  );
}

function GroupText(props: GroupProps) {
  const { target, device, page } = props.group;
  if (page !== undefined) return <PageText address={page} {...props} />;
  if (device !== undefined) return <DeviceText name={device} {...props} />;
  if (target === undefined) return <Runs isLink={false} {...props} />;
  return <AddressText target={target} {...props} />;
}

type InlineTextProps = {
  readonly children: string;
  readonly level?: number;
  readonly size?: InlineSize;
  readonly weight?: Weight;
  readonly align?: Alignment;
  readonly growing?: boolean;
};

export const InlineText = memo(function InlineText({
  children,
  size = 'normal',
  weight = '400',
  align = 'left',
  growing = false,
  level,
}: InlineTextProps) {
  const groups = useMemo(() => runGroups(parseInline(children, growing)), [children, growing]);
  const { letters, height, line } = useTextSize(size);
  const [hasGrown, setHasGrown] = useState(growing);
  if (growing && !hasGrown) setHasGrown(true);
  return (
    <Text
      select="text"
      fontSize={letters}
      lineHeight={height}
      fontWeight={weight}
      color="$color"
      text={align}
      {...(level === undefined ? {} : { role: 'heading', 'aria-level': level })}
    >
      {groups.map((group, index) => (
        <GroupText key={index} group={group} size={size} weight={weight} />
      ))}
      {hasGrown ? <SoftEdge at={children} grows={growing} lineHeight={line} /> : null}
    </Text>
  );
});
