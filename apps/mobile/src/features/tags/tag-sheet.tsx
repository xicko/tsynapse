import type { NewTag, Tag } from '@tsynapse/api';
import { ArrowRight, Check } from '@tamagui/lucide-icons';
import { BottomSheet, ChoiceGroup, TextField } from '@tsynapse/ui';
import { ChoiceList } from '@tsynapse/ui/choices/choice-list';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { useCallback, useEffect, useRef, useState } from 'react';
import { Text } from 'tamagui';
import { tsynapseNative } from 'tsynapse-native';

import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
import { useSheetForm } from '@/components/use-sheet-form';
import { failureMessage } from '@/hub/failure';

import { actionOf, targetIdOf, useTargets } from './tag-targets';
import { usualName, type ActionKind, type TargetKind } from './tag-words';
import { useChangeTag, useCreateTag, useForgetTag } from './tags-queries';
import { WriteSticker } from './write-sticker';

const sheetId = 'tag-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'tag-sheet': SheetDefinition<{ payload: { readonly tag: Tag } | undefined }>;
  }
}

const kinds = [
  { value: 'wake', label: 'Wake a computer' },
  { value: 'run-job', label: 'Run a job' },
  { value: 'start-rules', label: 'Only start rules' },
] as const;

const nothing: Readonly<Record<TargetKind, string>> = {
  wake: 'No computer here can be woken. The computer of the hub always stays on.',
  'run-job': 'There is no job yet. Make one under Schedules first.',
};

const hints: Readonly<Partial<Record<ActionKind, string>>> = {
  'run-job': 'With the app lock on, a job for an agent asks for the lock first.',
  'start-rules': 'Choose this tag in a rule, under Schedules, Rules.',
};

const usualKind = (tag: Tag | undefined): ActionKind =>
  kinds.find(({ value }) => value === tag?.action.kind)?.value ?? 'wake';

const nameForRules = 'Sticker';

const close = () => void SheetManager.hide(sheetId);

function useTagDraft(tag?: Tag) {
  const targets = useTargets();
  const [kind, setKind] = useState<ActionKind>(() => usualKind(tag));
  const [name, setName] = useState(tag?.name ?? '');
  const [picked, setPicked] = useState(tag && targetIdOf(tag.action));
  const shared = { kind, setKind, name, setName, setPicked };
  if (kind === 'start-rules') {
    const body = { name: name.trim() || nameForRules, action: { kind } };
    return { ...shared, list: undefined, target: undefined, placeholder: nameForRules, body };
  }
  const choices = targets[kind];
  const target = choices?.find(({ id }) => id === picked) ?? choices?.[0];
  const placeholder = target && usualName(kind, target.name);
  const body = target && {
    name: name.trim() || usualName(kind, target.name),
    action: actionOf(kind, target.id),
  };
  return { ...shared, list: { kind, choices }, target, placeholder, body };
}

type TagFieldsProps = {
  readonly draft: ReturnType<typeof useTagDraft>;
  readonly problem?: string | undefined;
};

function TagFields({ draft, problem }: TagFieldsProps) {
  const { kind, list, target } = draft;
  return (
    <SheetScroll>
      <ChoiceGroup
        label="What it does"
        choices={kinds}
        selected={kind}
        onSelect={draft.setKind}
        hint={hints[kind]}
      />
      {list?.choices?.length === 0 ? <Text color="$textMuted">{nothing[list.kind]}</Text> : null}
      {list?.choices?.length ? (
        <ChoiceList
          label={list.kind === 'wake' ? 'Computer' : 'Job'}
          choices={list.choices.map(({ id, name, detail }) => ({
            value: id,
            label: name,
            explanation: detail,
          }))}
          selected={target?.id}
          onSelect={draft.setPicked}
        />
      ) : null}
      <TextField
        label="Name"
        placeholder={draft.placeholder}
        value={draft.name}
        error={problem}
        maxLength={100}
        autoCapitalize="sentences"
        autoComplete="off"
        onChangeText={draft.setName}
      />
    </SheetScroll>
  );
}

function EditTag({ tag }: { readonly tag: Tag }) {
  const draft = useTagDraft(tag);
  const { mutateAsync } = useChangeTag(tag.id);
  const form = useSheetForm({ sheetId, fields: ['name'], failed: `${tag.name} was not changed` });
  const save = () => {
    const { body } = draft;
    if (!body) return;
    void form.save(async () => {
      const saved = await mutateAsync(body);
      return { title: `${saved.name} saved`, message: 'The sticker stays as it is.' };
    });
  };
  return (
    <BottomSheet id={sheetId} title="Edit tag">
      <TagFields draft={draft} problem={form.problems.name} />
      <FormButtons
        submitLabel="Save"
        icon={Check}
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={save}
      />
    </BottomSheet>
  );
}

function useUnfinishedTag() {
  const forget = useForgetTag();
  const unfinished = useRef<string>(undefined);
  const latest = useRef(forget);
  useEffect(() => {
    latest.current = forget;
  });
  useEffect(
    () => () => {
      if (unfinished.current) latest.current(unfinished.current);
    },
    [],
  );
  const written = useCallback(() => {
    unfinished.current = undefined;
  }, []);
  return { begin: ({ tag }: NewTag) => (unfinished.current = tag.id), written };
}

function CreateTag() {
  const draft = useTagDraft();
  const { mutate, data: made, error, isPending } = useCreateTag();
  const { begin, written } = useUnfinishedTag();
  const nfc = tsynapseNative.tags;
  return (
    <BottomSheet id={sheetId} title={made ? made.tag.name : 'New tag'}>
      {made && nfc ? (
        <WriteSticker nfc={nfc} code={made.code} onWritten={written} onClose={close} />
      ) : (
        <>
          <TagFields draft={draft} />
          <FormButtons
            submitLabel="Go on"
            icon={ArrowRight}
            busy={isPending}
            problem={error ? failureMessage(error) : undefined}
            onCancel={close}
            onSubmit={() => {
              if (draft.body) mutate(draft.body, { onSuccess: begin });
            }}
          />
        </>
      )}
    </BottomSheet>
  );
}

export function TagSheet({ payload }: SheetProps<'tag-sheet'>) {
  return payload ? <EditTag tag={payload.tag} /> : <CreateTag />;
}
