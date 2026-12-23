import { FolderOpen, Pause, Play, RotateCcw, Server, Signal, X } from '@tamagui/lucide-icons';
import { Button, Reveal } from '@tsynapse/ui';

import { chooseAgain, comesFromFolder } from './choose-again';
import { isRunning, mayTakeTheHub, type Remedy, type SentGroup, type Transfer } from './transfer';
import { useTransferEngine } from './use-transfers';

export type ButtonsProps = {
  readonly name: string;
  readonly group?: SentGroup | undefined;
  readonly transfers: readonly Transfer[];
};

const idsOf = (transfers: readonly Transfer[]) => transfers.map(({ record }) => record.id);

function remedyOf({ phase }: Transfer): Remedy {
  if (phase.name === 'needs-file') return 'choose';
  return phase.name === 'stopped' ? phase.remedy : 'none';
}

const inNeedOf = (transfers: readonly Transfer[], remedy: Remedy) =>
  transfers.filter((transfer) => remedyOf(transfer) === remedy);

function HubButton({ name, transfers }: ButtonsProps) {
  const engine = useTransferEngine();
  const waiting = transfers.filter(mayTakeTheHub);
  const moves = transfers.some(({ phase }) => phase.name === 'moving');
  return (
    <Reveal open={waiting.length > 0 && !moves} inGap="$3">
      <Button
        icon={Server}
        aria-label={`Send ${name} through the hub`}
        onPress={() => engine.takeTheHub(...idsOf(waiting))}
      >
        Send through the hub instead
      </Button>
    </Reveal>
  );
}

function MobileDataButton({ name, transfers }: ButtonsProps) {
  const { allowMobileData } = useTransferEngine();
  const waiting = transfers.filter(({ phase }) => phase.name === 'waiting-for-wifi');
  if (!allowMobileData) return null;
  return (
    <Reveal open={waiting.length > 0} inGap="$3">
      <Button
        icon={Signal}
        aria-label={`Use mobile data for ${name}`}
        onPress={() => allowMobileData(...idsOf(waiting))}
      >
        Use mobile data
      </Button>
    </Reveal>
  );
}

function ChooseButton({ name, group, transfers }: ButtonsProps) {
  const engine = useTransferEngine();
  const missing = inNeedOf(transfers, 'choose');
  const what = !group ? 'file' : comesFromFolder(group, missing) ? 'folder' : 'files';
  return (
    <Reveal open={missing.length > 0} inGap="$3">
      <Button
        icon={FolderOpen}
        aria-label={`Choose ${name} again`}
        onPress={() => void chooseAgain(engine, missing, group)}
      >
        {`Choose ${what}`}
      </Button>
    </Reveal>
  );
}

type AgainButtonProps = {
  readonly icon: typeof Play;
  readonly label: string;
  readonly text: string;
  readonly transfers: readonly Transfer[];
};

function AgainButton({ icon, label, text, transfers }: AgainButtonProps) {
  const engine = useTransferEngine();
  return (
    <Reveal open={transfers.length > 0} inGap="$3">
      <Button icon={icon} aria-label={label} onPress={() => engine.resume(...idsOf(transfers))}>
        {text}
      </Button>
    </Reveal>
  );
}

export function RemedyButtons(props: ButtonsProps) {
  const { name, transfers } = props;
  return (
    <>
      <HubButton {...props} />
      <MobileDataButton {...props} />
      <ChooseButton {...props} />
      <AgainButton
        icon={RotateCcw}
        label={`Start ${name} again`}
        text="Start again"
        transfers={inNeedOf(transfers, 'restart')}
      />
      <AgainButton
        icon={Play}
        label={`Continue ${name}`}
        text="Continue"
        transfers={inNeedOf(transfers, 'continue')}
      />
    </>
  );
}

type IconButtonProps = {
  readonly icon: typeof Play;
  readonly label: string;
  readonly onPress: () => void;
};

function IconButton({ icon, label, onPress }: IconButtonProps) {
  return <Button look="ghost" width={44} p={0} icon={icon} aria-label={label} onPress={onPress} />;
}

export function PauseButton({ name, transfers }: ButtonsProps) {
  const engine = useTransferEngine();
  const running = transfers.filter(isRunning);
  if (running.length > 0) {
    return (
      <IconButton
        icon={Pause}
        label={`Pause ${name}`}
        onPress={() => engine.pause(...idsOf(running))}
      />
    );
  }
  const paused = transfers.filter(({ phase }) => phase.name === 'paused');
  if (paused.length === 0) return null;
  return (
    <IconButton
      icon={Play}
      label={`Continue ${name}`}
      onPress={() => engine.resume(...idsOf(paused))}
    />
  );
}

type RemoveButtonProps = {
  readonly name: string;
  readonly settled: boolean;
  readonly onPress: () => void;
};

export function RemoveButton({ name, settled, onPress }: RemoveButtonProps) {
  return (
    <IconButton icon={X} label={`${settled ? 'Dismiss' : 'Remove'} ${name}`} onPress={onPress} />
  );
}
