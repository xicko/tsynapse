import { act } from '@testing-library/react-native';
import type { RecordingOptions, RecordingOptionsAndroid } from 'expo-audio';
import { Directory, File, Paths } from 'expo-file-system';

type Options = Partial<RecordingOptions> & RecordingOptionsAndroid;
type Status = { readonly hasError: boolean };
type Listener = (status: Status) => void;

const quiet = -50;
export const bytesPerMillisecond = 8;
const folder = () => new Directory(Paths.document, 'Audio');

export const microphone = {
  granted: false,
  mayAskAgain: true,
  answers: true,
  asked: 0,
  isTaken: false,
  isDead: false,
  loudness: quiet,
  beforeStart: undefined as (() => void) | undefined,
  options: undefined as Options | undefined,
  running: undefined as AudioRecorder | undefined,
};

class AudioRecorder {
  private readonly listeners = new Set<Listener>();
  private startedAt = 0;
  private file: File | undefined;

  constructor(private readonly options: Options) {}

  prepareToRecordAsync(): Promise<void> {
    if (!microphone.granted || microphone.isTaken) {
      return Promise.reject(new Error('The microphone is in use'));
    }
    microphone.beforeStart?.();
    const { fileName, extension } = this.options;
    if (!fileName || !extension) return Promise.reject(new Error('The file has no name'));
    microphone.options = this.options;
    folder().create({ intermediates: true, idempotent: true });
    this.file = new File(folder(), `${fileName}${extension}`);
    return Promise.resolve();
  }

  record(): void {
    this.startedAt = Date.now();
    this.save(1);
    microphone.running = this;
  }

  save(millis = Date.now() - this.startedAt): void {
    this.file?.writeSync(new Uint8Array(microphone.isDead ? 0 : millis * bytesPerMillisecond));
  }

  getStatus() {
    return {
      isRecording: true,
      durationMillis: Date.now() - this.startedAt,
      ...(this.options.isMeteringEnabled ? { metering: microphone.loudness } : {}),
    };
  }

  stop(): Promise<void> {
    this.save();
    microphone.running = undefined;
    return Promise.resolve();
  }

  release(): void {
    this.listeners.clear();
  }

  addListener(_: string, listener: Listener) {
    this.listeners.add(listener);
    return { remove: () => this.listeners.delete(listener) };
  }

  break(): void {
    for (const listener of this.listeners) listener({ hasError: true });
  }
}

export const AudioModule = { AudioRecorder };

const answer = () => ({
  granted: microphone.granted,
  canAskAgain: microphone.mayAskAgain,
});

export const getRecordingPermissionsAsync = () => Promise.resolve(answer());

export function requestRecordingPermissionsAsync() {
  microphone.asked += 1;
  microphone.granted = microphone.answers;
  return Promise.resolve(answer());
}

export function breakMicrophone(): Promise<void> {
  return act(async () => {
    microphone.running?.break();
    await Promise.resolve();
  });
}

export function recordedFiles(): readonly string[] {
  return folder().exists
    ? folder()
        .list()
        .map(({ name }) => name)
    : [];
}

export function recordedSound(): readonly Uint8Array[] {
  return recordedFiles().map((name) => new File(folder(), name).bytesSync());
}

export function resetMicrophone(): void {
  if (folder().exists) folder().delete();
  Object.assign(microphone, {
    granted: false,
    mayAskAgain: true,
    answers: true,
    asked: 0,
    isTaken: false,
    isDead: false,
    loudness: quiet,
    beforeStart: undefined,
    options: undefined,
    running: undefined,
  });
}
