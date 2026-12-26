import type { AgentSession } from '@tsynapse/api';
import { FileDiff, SquareTerminal } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import type { ComponentProps } from 'react';

import { useShownItem } from '@/navigation/details/shown-item';
import { useHasDetails } from '@/navigation/layout-store';

import { closeBeside, openChanges } from '../open-agent';

import { useSessionTerminal } from './use-session-terminal';

type PanelButtonProps = Pick<ComponentProps<typeof Button>, 'icon' | 'busy' | 'onPress'> & {
  readonly label: string;
  readonly isOpen: boolean;
};

function PanelButton({ label, isOpen, ...button }: PanelButtonProps) {
  const opensBeside = useHasDetails();
  return (
    <Button
      {...button}
      look={isOpen ? 'selected' : 'ghost'}
      aria-label={label}
      {...(opensBeside ? { 'aria-expanded': isOpen } : {})}
      width={44}
      height={44}
      p={0}
    />
  );
}

function TerminalButton({ session }: { readonly session: AgentSession }) {
  const { isOffered, isPending, show } = useSessionTerminal(session);
  const isOpen = useShownItem('terminal').shown !== undefined;
  if (!isOffered && !isOpen) return null;
  return (
    <PanelButton
      label="Terminal in this folder"
      icon={<SquareTerminal size={18} />}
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
        label="Show what changed"
        icon={<FileDiff size={18} />}
        isOpen={isOpen}
        onPress={() => (isOpen ? closeBeside(session.id) : openChanges(session.id))}
      />
    </>
  );
}
