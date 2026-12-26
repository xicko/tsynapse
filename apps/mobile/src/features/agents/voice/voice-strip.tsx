import { Button, FieldNote, Reveal, Swap } from '@tsynapse/ui';
import { useState, type ReactNode } from 'react';
import { Linking, useWindowDimensions } from 'react-native';
import { Spinner, Text, View, XStack, YStack } from 'tamagui';

import { GivingWay } from '@/components/giving-way';

import { useRoomForField } from '../room-for-field';

import { LevelMeter } from './level-meter';
import { useLiveStore } from './live-store';
import { LiveWords } from './live-words';
import { useRecordingStore, type Note, type Reason, type Recording } from './recording-store';
import { offersVoice, type Voice } from './use-voice';

const stripWithField = 96;

const deaf =
  'Nothing is heard. A call or another app may have the microphone, or it is switched off.';

const reasons: Record<Reason, string> = {
  away: 'Paused, because this page was not in front. What you said is still here.',
  closed: 'The app was closed. What you said is still here.',
  broken: 'The phone ended the recording. What you said until then is still here.',
  taken_back: 'What you said is still here.',
  wordless: 'No words were found. The recording is still here.',
  cut: 'The phone stopped listening before the end, so no text was taken over. The recording is still here.',
  busy: 'The speech recognition of the phone is busy. The recording is still here.',
  no_english:
    'The speech recognition of the phone has no English yet. The recording is still here.',
  failed: 'The phone could not turn it into text. The recording is still here.',
};

const triesFirst = new Set<Reason>(['away', 'closed', 'broken', 'taken_back']);

const notes: Record<Note, string> = {
  impossible:
    'Speaking needs Android 13 or newer with speech recognition on the phone itself. The microphone of your keyboard works here.',
  needs_english:
    'Your voice stays on this phone, so it needs English for its speech recognition. It is downloaded once.',
  refused: 'tsynapse may not use the microphone. Press the microphone to be asked again.',
  blocked: 'tsynapse may not use the microphone. You can allow it in the settings of this phone.',
};

function clock(seconds: number): string {
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`;
}

function Words({ children }: { readonly children: ReactNode }) {
  return (
    <Text aria-live="polite" fontSize="$2" color="$color">
      {children}
    </Text>
  );
}

function Clock({ draft, millis }: { readonly draft: string; readonly millis: number }) {
  const seconds = useRecordingStore((state) => state.seconds[draft]);
  return (
    <Text role="timer" minW={44} fontVariant={['tabular-nums']} color="$color">
      {clock(seconds ?? Math.floor(millis / 1_000))}
    </Text>
  );
}

function RecordingPart({ voice }: { readonly voice: Voice }) {
  const { doing, draft, recording, finish, cancel } = voice;
  const isOff = doing?.name !== 'recording';
  return (
    <XStack items="center" gap="$2" minH={44} role="group" aria-label="Recording">
      <Clock draft={draft} millis={recording?.millis ?? 0} />
      <View flex={1}>
        <LevelMeter />
      </View>
      <Button aria-label="Cancel the recording" disabled={isOff} onPress={cancel}>
        Cancel
      </Button>
      <Button aria-label="Stop the recording" disabled={isOff} onPress={finish}>
        Stop
      </Button>
    </XStack>
  );
}

function RecognizingPart({ voice }: { readonly voice: Voice }) {
  return (
    <XStack items="center" gap="$2" minH={44}>
      <Spinner size="small" color="$textMuted" />
      <View flex={1}>
        <Words>Turning it into text…</Words>
      </View>
      <Button aria-label="Cancel the recording" onPress={voice.cancel}>
        Cancel
      </Button>
    </XStack>
  );
}

type SpeakingPartProps = { readonly voice: Voice; readonly hasRoomForWords: boolean };

function SpeakingPart({ voice, hasRoomForWords }: SpeakingPartProps) {
  const { doing, draft } = voice;
  const isRecording = doing?.name !== 'recognizing';
  const trouble = doing?.name === 'recording' && doing.isDeaf ? deaf : undefined;
  return (
    <YStack gap={hasRoomForWords ? '$1' : '$2'}>
      <Swap at={isRecording ? 'recording' : 'recognizing'}>
        {isRecording ? <RecordingPart voice={voice} /> : <RecognizingPart voice={voice} />}
      </Swap>
      {hasRoomForWords ? (
        <LiveWords draft={draft} isRecording={isRecording} trouble={trouble} />
      ) : (
        <FieldNote hint={trouble} />
      )}
    </YStack>
  );
}

type KeptPartProps = { readonly voice: Voice; readonly recording: Recording };

function KeptPart({ voice, recording: { reason, millis } }: KeptPartProps) {
  const length = millis > 0 ? ` ${clock(Math.floor(millis / 1_000))}` : '';
  return (
    <YStack gap="$2" role="group" aria-label={`Kept recording${length}`}>
      <Words>{reasons[reason]}</Words>
      <XStack gap="$2" flexWrap="wrap" justify="flex-end">
        <Button aria-label="Delete the recording" onPress={voice.cancel}>
          Delete
        </Button>
        <Button aria-label="Go on recording" onPress={voice.speak}>
          Go on
        </Button>
        <Button onPress={voice.turnIntoText}>
          {triesFirst.has(reason) ? 'Turn into text' : 'Try again'}
        </Button>
      </XStack>
    </YStack>
  );
}

function NotePart({ voice, note }: { readonly voice: Voice; readonly note: Note }) {
  const [isLoading, setLoading] = useState(false);
  const load = async () => {
    setLoading(true);
    await voice.getEnglish();
    setLoading(false);
  };
  return (
    <YStack gap="$2">
      <Words>{notes[note]}</Words>
      <XStack gap="$2" flexWrap="wrap" justify="flex-end">
        <Button onPress={voice.closeNote}>
          {note === 'needs_english' || note === 'blocked' ? 'Not now' : 'OK'}
        </Button>
        {note === 'needs_english' ? (
          <Button busy={isLoading} onPress={() => void load()}>
            Get English
          </Button>
        ) : null}
        {note === 'blocked' ? (
          <Button onPress={() => void Linking.openSettings()}>Open settings</Button>
        ) : null}
      </XStack>
    </YStack>
  );
}

type Shown = { readonly at: string; readonly part: ReactNode };

function partOf(voice: Voice, hasRoomForWords: boolean): Shown | undefined {
  const { doing, note, recording } = voice;
  if (note) return { at: note, part: <NotePart voice={voice} note={note} /> };
  if (!recording || (doing?.name === 'starting' && doing.isNew)) return undefined;
  if (doing) {
    const part = <SpeakingPart voice={voice} hasRoomForWords={hasRoomForWords} />;
    return { at: 'speaking', part };
  }
  return { at: 'kept', part: <KeptPart voice={voice} recording={recording} /> };
}

type VoiceStripProps = { readonly voice: Voice; readonly below: boolean };

function VoiceStrip({ voice, below }: VoiceStripProps) {
  const hasRoomForWords = useLiveStore(({ byDraft }) => voice.draft in byDraft);
  const shown = partOf(voice, hasRoomForWords);
  return (
    <Reveal open={shown !== undefined} follows>
      {shown ? (
        <View {...(below ? { pt: '$2' } : { pb: '$2' })}>
          <Swap at={shown.at}>{shown.part}</Swap>
        </View>
      ) : null}
    </Reveal>
  );
}

type WithVoiceProps = {
  readonly voice: Voice;
  readonly tallest?: number;
  readonly below?: boolean;
  readonly children: ReactNode;
};

export function WithVoice({ voice, tallest = Infinity, below = false, children }: WithVoiceProps) {
  const scale = Math.max(useWindowDimensions().fontScale, 1);
  const room = Math.max(useRoomForField(), stripWithField * scale);
  const limit = Math.min(tallest * scale, room);
  if (!offersVoice) return children;
  const strip = (
    <GivingWay when="late">
      <VoiceStrip voice={voice} below={below} />
    </GivingWay>
  );
  return (
    <YStack {...(Number.isFinite(limit) ? { maxH: limit } : {})}>
      {below ? null : strip}
      {children}
      {below ? strip : null}
    </YStack>
  );
}
