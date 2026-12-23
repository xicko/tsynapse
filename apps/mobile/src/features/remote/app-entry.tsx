import type { DeviceApp } from '@tsynapse/api';
import { ChevronDown, ChevronUp } from '@tamagui/lucide-icons';
import { Button, Row } from '@tsynapse/ui';
import { Text, XStack, YStack } from 'tamagui';

import { nameOf, type AppAction } from './apps';

const actions = [
  { action: 'open', label: 'Open' },
  { action: 'stop', label: 'Stop' },
  { action: 'info', label: 'App info' },
  { action: 'uninstall', label: 'Uninstall' },
] as const;

type AppEntryProps = {
  readonly app: DeviceApp;
  readonly expanded: boolean;
  readonly running: AppAction | undefined;
  readonly onToggle: () => void;
  readonly onAct: (action: AppAction) => void;
};

function AppActions({ app, running, onAct }: Pick<AppEntryProps, 'app' | 'running' | 'onAct'>) {
  const name = nameOf(app);
  const offered = app.system ? actions.filter(({ action }) => action !== 'uninstall') : actions;
  return (
    <YStack px="$4" pb="$3" gap="$2">
      <XStack role="group" aria-label={`Actions for ${name}`} flexWrap="wrap" gap="$2">
        {offered.map(({ action, label }) => (
          <Button
            key={action}
            height={44}
            px="$3"
            look={action === 'uninstall' ? 'dangerSoft' : 'secondary'}
            aria-label={`${label}: ${name}`}
            busy={running === action}
            disabled={running !== undefined}
            onPress={() => onAct(action)}
          >
            {label}
          </Button>
        ))}
      </XStack>
      {app.system ? (
        <Text fontSize="$2" color="$textMuted">
          It came with the phone and cannot be uninstalled.
        </Text>
      ) : null}
    </YStack>
  );
}

export function AppEntry({ app, expanded, running, onToggle, onAct }: AppEntryProps) {
  const Chevron = expanded ? ChevronUp : ChevronDown;
  return (
    <YStack bg="$surface">
      <Row
        title={nameOf(app)}
        titleLines={2}
        detail={app.name ? app.package : undefined}
        shown={expanded}
        trailing={<Chevron size={18} color="$textFaint" />}
        onPress={onToggle}
      />
      {expanded ? <AppActions app={app} running={running} onAct={onAct} /> : null}
    </YStack>
  );
}
