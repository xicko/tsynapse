import type { CameraPlan, CameraState, TsynapseNative } from 'tsynapse-native';

export const noCamera = () => ({
  camera: null as CameraPlan | null,
  photoAccess: 'none' as CameraState['access'],
  photosAllowed: 'all' as CameraState['access'],
  asksForPhotos: true,
  cameraListeners: new Set<() => void>(),
});

type PhoneWithCamera = ReturnType<typeof noCamera> & { readonly calls: string[] };

export const cameraOf = (phone: PhoneWithCamera): TsynapseNative['camera'] => ({
  read: () => Promise.resolve({ access: phone.photoAccess, plan: phone.camera }),
  onChanged: (listener) => {
    phone.cameraListeners.add(listener);
    return () => phone.cameraListeners.delete(listener);
  },
  askForAccess: () => {
    phone.calls.push('ask for photos');
    if (phone.asksForPhotos) phone.photoAccess = phone.photosAllowed;
    return Promise.resolve({ canAskAgain: phone.asksForPhotos });
  },
  choose: ({ computerId, computerName, ...choice }) => {
    const kept = phone.camera ?? { sent: 0, lastSentAt: null, waiting: 0, obstacle: null };
    phone.camera = { ...kept, ...choice, computer: { id: computerId, name: computerName } };
    return Promise.resolve(true);
  },
  turnOff: () => {
    phone.camera = null;
    return Promise.resolve();
  },
});
