export type ScreenshotObstacle = {
  readonly reason:
    | 'no-access'
    | 'hub-away'
    | 'hub-too-old'
    | 'computer-away'
    | 'computer-gone'
    | 'computer-too-old'
    | 'computer-refuses'
    | 'wifi';
  readonly waiting: number;
  readonly detail: string | null;
};

export type ScreenshotState = {
  readonly folder: string;
  readonly computer: { readonly id: string; readonly name: string };
  readonly sent: number;
  readonly lastSentAt: number | null;
  readonly obstacle: ScreenshotObstacle | null;
};

export type Screenshots = {
  readonly read: () => Promise<ScreenshotState | null>;
  readonly turnOn: (
    computerId: string,
    computerName: string,
  ) => Promise<'on' | 'cancelled' | 'other-folder'>;
  readonly turnOff: () => Promise<void>;
};

export type CameraChoice = {
  readonly computerId: string;
  readonly computerName: string;
  readonly folder: string;
  readonly everything: boolean;
  readonly onlyCharging: boolean;
};

export type CameraObstacle = {
  readonly reason: ScreenshotObstacle['reason'] | 'charger';
  readonly waiting: number;
  readonly detail: string | null;
};

export type CameraPlan = Pick<CameraChoice, 'folder' | 'everything' | 'onlyCharging'> & {
  readonly computer: { readonly id: string; readonly name: string };
  readonly sent: number;
  readonly lastSentAt: number | null;
  readonly waiting: number;
  readonly obstacle: CameraObstacle | null;
};

export type CameraState = {
  readonly access: 'all' | 'selected' | 'none';
  readonly plan: CameraPlan | null;
};

export type CameraPhotos = {
  readonly read: () => Promise<CameraState>;
  readonly onChanged: (listener: () => void) => () => void;
  readonly askForAccess: () => Promise<{ readonly canAskAgain: boolean }>;
  readonly choose: (choice: CameraChoice) => Promise<boolean>;
  readonly turnOff: () => Promise<void>;
};
