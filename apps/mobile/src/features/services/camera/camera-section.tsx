import { t } from '@lingui/core/macro';
import { ChoiceGroup, Group, Reveal, Row, SwitchRow, Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';
import type { CameraChoice, CameraPhotos, CameraPlan, CameraState } from 'tsynapse-native';

import { explains } from '@/explained/explained-sheet';
import { useDevices } from '@/features/devices/devices-queries';
import { useThisDevice } from '@/features/settings/use-this-device';
import { openSheet } from '@/sheets/open-sheet';

import { useComputersForFiles, type Computer } from '../screenshots/use-computers';
import { Hint } from '../service-rows';
import { suggestedFolder } from './camera-folder';
import { progressText } from './camera-texts';
import { useCamera } from './use-camera';

type ChosenProps = {
  readonly access: CameraState['access'];
  readonly plan: CameraPlan;
  readonly computers: readonly Computer[];
  readonly onChange: (changed: Partial<CameraChoice>) => void;
  readonly onAllowAll: () => void;
};

const chosenOf = ({ computer }: CameraPlan, computers: readonly Computer[]): Computer =>
  computers.find(({ id }) => id === computer.id) ?? computer;

function useSuggestedFolder(): string {
  const { data: me } = useThisDevice();
  const { data: devices } = useDevices();
  return suggestedFolder(devices?.find(({ id }) => id === me?.deviceId)?.displayName);
}

function Access({ access, onAllowAll }: Pick<ChosenProps, 'access' | 'onAllowAll'>) {
  return (
    <Reveal open={access !== 'all'} inGap="$3">
      <YStack gap="$2">
        {access === 'selected' ? (
          <Text role="status" px="$4" fontSize="$2" color="$color">
            {t`Only the photos that you selected are copied.`}
          </Text>
        ) : null}
        <Group>
          <Row title={t`Allow all photos`} icon="allowed" onPress={onAllowAll} />
        </Group>
      </YStack>
    </Reveal>
  );
}

function Chosen({ access, plan, computers, onChange, onAllowAll }: ChosenProps) {
  const { id, name } = chosenOf(plan, computers);
  const isOffered = computers.some((computer) => computer.id === id);
  const offered = isOffered ? computers : [plan.computer, ...computers];
  const sendTo = (chosenId: string) => {
    const chosen = offered.find((computer) => computer.id === chosenId);
    if (chosen && chosen.id !== id) onChange({ computerId: chosen.id, computerName: chosen.name });
  };
  const progress = progressText(plan, name);
  return (
    <YStack gap="$3">
      {offered.length > 1 ? (
        <YStack px="$4">
          <ChoiceGroup
            label={t`Computer`}
            choices={offered.map((one) => ({ value: one.id, label: one.name }))}
            selected={id}
            onSelect={sendTo}
          />
        </YStack>
      ) : null}
      <YStack px="$4">
        <ChoiceGroup
          label={t`Photos and videos`}
          choices={[
            { value: 'new', label: t`From now on` },
            { value: 'all', label: t`Also all that are here` },
          ]}
          selected={plan.everything ? 'all' : 'new'}
          onSelect={(which) => onChange({ everything: which === 'all' })}
        />
      </YStack>
      <Group>
        <Row
          title={t`Folder on the computer`}
          icon="folder"
          detail={plan.folder}
          onPress={() =>
            void openSheet('camera-folder-sheet', {
              folder: plan.folder,
              onChoose: (folder) => onChange({ folder }),
            })
          }
        />
        <SwitchRow
          label={t`Only while charging`}
          icon="battery"
          value={plan.onlyCharging}
          onChange={(onlyCharging) => onChange({ onlyCharging })}
        />
      </Group>
      <Reveal open={progress !== ''} inGap="$3">
        <Text role="status" px="$4" fontSize="$2" color="$color">
          {progress}
        </Text>
      </Reveal>
      <Access access={access} onAllowAll={onAllowAll} />
    </YStack>
  );
}

export function CameraSection({ camera }: { readonly camera: CameraPhotos }) {
  const { state, choose, allowAll, stop, isPending } = useCamera(camera);
  const computers = useComputersForFiles();
  const folder = useSuggestedFolder();
  const [first] = computers ?? [];
  if (!state || (!state.plan && !computers)) return null;
  const { access, plan } = state;
  const target = plan ? chosenOf(plan, computers ?? []) : first;
  if (!target) {
    return <Hint>{t`To copy photos, turn on "Receive files" on a computer.`}</Hint>;
  }
  const change = (changed: Partial<CameraChoice>) =>
    choose({
      computerId: target.id,
      computerName: target.name,
      folder: plan?.folder ?? folder,
      everything: plan?.everything ?? false,
      onlyCharging: plan?.onlyCharging ?? false,
      ...changed,
    });
  return (
    <YStack gap="$2">
      <Group>
        <SwitchRow
          label={t`Copy photos and videos`}
          icon="camera"
          hint={t`To ${{ computer: target.name }}, only on Wi-Fi`}
          value={plan !== null}
          saving={isPending}
          disabled={isPending}
          onInfo={explains('camera')}
          onChange={(on) => (on ? change({}) : stop())}
        />
      </Group>
      <Reveal open={plan !== null} inGap="$2">
        {plan ? (
          <Chosen
            access={access}
            plan={plan}
            computers={computers ?? []}
            onChange={change}
            onAllowAll={allowAll}
          />
        ) : null}
      </Reveal>
    </YStack>
  );
}
