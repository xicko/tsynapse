import {
  ExpoSpeechRecognitionModule,
  type ExpoSpeechRecognitionErrorCode,
  type ExpoSpeechRecognitionErrorEvent,
  type ExpoSpeechRecognitionOptions,
} from 'expo-speech-recognition';

type Failure = ExpoSpeechRecognitionErrorCode;
type Listener = { readonly remove: () => void };

export type Session = {
  readonly ended: Promise<Failure | undefined>;
  readonly stop: () => void;
  readonly abort: () => void;
};

const endsWithin = 2_000;
const neverStarted = -1;

let earlier: Promise<unknown> = Promise.resolve();

const couldNotStart = ({ error, code }: ExpoSpeechRecognitionErrorEvent) =>
  code === neverStarted && error !== 'aborted';

export function openSession(
  options: ExpoSpeechRecognitionOptions,
  onWords: (words: string, areSettled: boolean) => void,
): Session {
  let state: 'waits' | 'runs' | 'is over' = 'waits';
  let isOurs = false;
  let failure: Failure | undefined;
  let limit: ReturnType<typeof setTimeout> | undefined;
  let listeners: readonly Listener[] = [];
  let tellEnd: (failure: Failure | undefined) => void;
  const ended = new Promise<Failure | undefined>((resolve) => {
    tellEnd = resolve;
  });

  const close = () => {
    state = 'is over';
    clearTimeout(limit);
    for (const listener of listeners) listener.remove();
    tellEnd(failure);
  };

  const start = () => {
    if (state !== 'waits') return;
    state = 'runs';
    listeners = [
      ExpoSpeechRecognitionModule.addListener('audiostart', () => {
        isOurs = true;
      }),
      ExpoSpeechRecognitionModule.addListener('result', ({ results, isFinal }) => {
        const words = results[0]?.transcript.trim();
        if (isOurs && words) onWords(words, isFinal);
      }),
      ExpoSpeechRecognitionModule.addListener('error', (event) => {
        isOurs ||= couldNotStart(event) || limit !== undefined;
        if (isOurs) failure ??= event.error;
      }),
      ExpoSpeechRecognitionModule.addListener('end', () => {
        if (isOurs) close();
      }),
    ];
    try {
      ExpoSpeechRecognitionModule.start(options);
    } catch {
      failure = 'unknown';
      close();
    }
  };

  void earlier.then(start);
  earlier = Promise.all([earlier, ended]);
  return {
    ended,
    stop: () => {
      if (state === 'runs') ExpoSpeechRecognitionModule.stop();
    },
    abort: () => {
      if (state === 'is over' || limit) return;
      failure = 'aborted';
      if (state === 'waits') {
        close();
        return;
      }
      limit = setTimeout(close, endsWithin);
      ExpoSpeechRecognitionModule.abort();
    },
  };
}
