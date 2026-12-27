import { t } from '@lingui/core/macro';
export class CameraRefusedError extends Error {
  constructor() {
    super(t`tsynapse may not use the camera. You can allow it in the settings of this phone.`);
    this.name = 'CameraRefusedError';
  }
}
