import { t } from '@lingui/core/macro';
import { BelowRow, FieldNote, Reveal } from '@tsynapse/ui';

import type { DesktopShell, DesktopState } from '@/desktop/desktop-shell';

import { DesktopSwitch } from './desktop-switch';

type ShowCameraProps = {
  readonly shell: DesktopShell;
  readonly state: DesktopState;
};

export function ShowCamera({ shell, state }: ShowCameraProps) {
  if (state.camera === undefined) {
    return null;
  }
  const problem = state.camera ? state.cameraProblem : undefined;
  return (
    <>
      <DesktopSwitch
        label={t`Show the camera`}
        icon="camera"
        hint={t`Only to you. A message shows each time`}
        value={state.camera}
        change={shell.setCamera}
      />
      <Reveal open={Boolean(problem)}>
        <BelowRow>
          <FieldNote hint={problem ?? undefined} />
        </BelowRow>
      </Reveal>
    </>
  );
}
