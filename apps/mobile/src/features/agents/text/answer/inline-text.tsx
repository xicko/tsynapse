import { memo, useMemo, useState, type ReactNode } from 'react';
import { Platform } from 'react-native';
import { Text } from 'tamagui';

import { openDevice } from '@/features/devices/use-device-menu';

import { useNamedDevice } from '../../computers/named-device';
import { usePages } from '../../pages/pages-of';
import { namesAnother, siteAt, type SiteAddress } from '../../sites/site-address';
import { useOpenSite } from '../../sites/site-queries';
import type { Alignment } from '../markdown/blocks';
import { parseInline } from '../markdown/inline';
import { codeStyle } from '../monospace';
import { revealHidden } from '../plain-text';

import { agreesToOpen, askToOpen } from './ask-to-open';
import { runGroups, type Run, type RunGroup } from './runs';
import { SoftEdge } from './soft-edge';

const sizes = {
  small: { size: '$2', code: '$1', line: 20 },
  normal: { size: '$4', code: '$2', line: 24 },
  large: { size: '$5', code: '$4', line: 26 },
  largest: { size: '$6', code: '$5', line: 28 },
} as const;

export type InlineSize = keyof typeof sizes;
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
  const shown = revealHidden(text);
  if (!isCode && !isStrong && !isEmphasis && !isDeleted && !isLink) return shown;
  return (
    <Text
      color={isLink ? '$infoText' : '$color'}
      fontWeight={isStrong ? '700' : weight}
      fontStyle={isEmphasis ? 'italic' : 'normal'}
      textDecorationLine={lineOf(isLink, isDeleted)}
      {...(isCode ? { style: codeStyle, fontSize: sizes[size].code, bg: '$field' } : {})}
    >
      {shown}
    </Text>
  );
}

type LinkProps = { readonly open: () => void; readonly children: ReactNode };

function LinkText({ open, children }: LinkProps) {
  const keys = {
    tabIndex: 0,
    onKeyDown: ({ key }: { readonly key: string }) => {
      if (key === 'Enter') open();
    },
  } as const;
  return (
    <Text
      role="link"
      color="$infoText"
      cursor="pointer"
      focusVisibleStyle={{ outlineColor: '$outlineColor', outlineStyle: 'solid', outlineWidth: 2 }}
      onPress={open}
      {...(Platform.OS === 'web' ? keys : {})}
    >
      {children}
    </Text>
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
    <LinkText open={() => openDevice(device)}>
      <Runs isLink {...group} />
    </LinkText>
  );
}

function PageText({ address, ...group }: GroupProps & { readonly address: string }) {
  const pages = usePages();
  if (pages) {
    return (
      <LinkText open={() => pages.openAt(address)}>
        <Runs isLink {...group} />
      </LinkText>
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
    if (!namesAnother(text, site) || (await agreesToOpen(target))) mutate(site.path);
  };
  return (
    <LinkText open={() => void open()}>
      <Runs isLink {...group} />
    </LinkText>
  );
}

function AddressText({ target, ...group }: GroupProps & { readonly target: string }) {
  const pages = usePages();
  const site = siteAt(target);
  if (pages && site) {
    return <SiteLink target={target} site={site} sessionId={pages.sessionId} {...group} />;
  }
  return (
    <LinkText open={() => void askToOpen(target)}>
      <Runs isLink {...group} />
    </LinkText>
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
  const [hasGrown, setHasGrown] = useState(growing);
  if (growing && !hasGrown) setHasGrown(true);
  return (
    <Text
      select="text"
      fontSize={sizes[size].size}
      lineHeight={sizes[size].size}
      fontWeight={weight}
      color="$color"
      text={align}
      {...(level === undefined ? {} : { role: 'heading', 'aria-level': level })}
    >
      {groups.map((group, index) => (
        <GroupText key={index} group={group} size={size} weight={weight} />
      ))}
      {hasGrown ? <SoftEdge at={children} grows={growing} lineHeight={sizes[size].line} /> : null}
    </Text>
  );
});
