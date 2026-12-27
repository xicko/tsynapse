import { t } from '@lingui/core/macro';
import type { DeviceApp } from '@tsynapse/api';
import { Button, Reveal, Row, Text, withoutPicture } from '@tsynapse/ui';
import { FoldArrow } from '@tsynapse/ui/show/fold';
import { XStack, YStack } from 'tamagui';

import { nameOf, type AppAction } from './apps';

const actions = [
  { action: 'open', label: t`Open` },
  { action: 'stop', label: t`Stop` },
  { action: 'info', label: t`App info` },
  { action: 'uninstall', label: t`Uninstall` },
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
    <YStack px="$4" py="$3" gap="$2">
      <XStack role="group" aria-label={t`Actions for ${name}`} flexWrap="wrap" gap="$2">
        {offered.map(({ action, label }) => (
          <Button
            key={action}
            height="$true"
            px="$3"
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
          {t`It came with the phone and cannot be uninstalled.`}
        </Text>
      ) : null}
    </YStack>
  );
}

export function AppEntry({ app, expanded, running, onToggle, onAct }: AppEntryProps) {
  return (
    <YStack bg="$surface">
      <Row
        title={nameOf(app)}
        titleLines={2}
        icon={withoutPicture('a list of apps, all the same')}
        detail={app.name ? app.package : undefined}
        shown={expanded}
        expanded={expanded}
        trailing={<FoldArrow open={expanded} />}
        onPress={onToggle}
      />
      <Reveal open={expanded}>
        <AppActions app={app} running={running} onAct={onAct} />
      </Reveal>
    </YStack>
  );
}
