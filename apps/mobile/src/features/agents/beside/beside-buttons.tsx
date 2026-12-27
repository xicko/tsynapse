import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { FileDiff, SquareTerminal } from '@tamagui/lucide-icons';
import { IconButton } from '@tsynapse/ui';
import type { ComponentProps } from 'react';

import { useShownItem } from '@/navigation/details/shown-item';
import { useHasDetails } from '@/navigation/layout-store';

import { closeBeside, openChanges } from '../open-agent';

import { useSessionTerminal } from './use-session-terminal';

type PanelButtonProps = Pick<
  ComponentProps<typeof IconButton>,
  'busy' | 'icon' | 'label' | 'onPress'
> & { readonly isOpen: boolean };

function PanelButton({ isOpen, ...button }: PanelButtonProps) {
  const opensBeside = useHasDetails();
  return (
    <IconButton
      {...button}
      iconSize="$icon.standard"
      look={isOpen ? 'selected' : 'ghost'}
      {...(opensBeside ? { 'aria-expanded': isOpen } : {})}
    />
  );
}

function TerminalButton({ session }: { readonly session: AgentSession }) {
  const { isOffered, isPending, show } = useSessionTerminal(session);
  const isOpen = useShownItem('terminal').shown !== undefined;
  if (!isOffered && !isOpen) return null;
  return (
    <PanelButton
      label={t`Terminal in this folder`}
      icon={SquareTerminal}
      busy={isPending}
      isOpen={isOpen}
      onPress={() => (isOpen ? closeBeside(session.id) : show())}
    />
  );
}

export function BesideButtons({ session }: { readonly session: AgentSession }) {
  const isOpen = useShownItem('changes').isShown(session.id) === true;
  return (
    <>
      {useHasDetails() ? <TerminalButton session={session} /> : null}
      <PanelButton
        label={t`Show what changed`}
        icon={FileDiff}
        isOpen={isOpen}
        onPress={() => (isOpen ? closeBeside(session.id) : openChanges(session.id))}
      />
    </>
  );
}
