import { showToast } from '@tsynapse/ui';
import { useEffect, useRef, useState } from 'react';
import { SheetManager, type Sheets } from 'react-native-actions-sheet';

import { failureMessage, fieldErrors } from '@/hub/failure';

type FieldProblems<Field extends string> = Partial<Record<Field, string>>;
type Problems<Field extends string> = {
  readonly fields: FieldProblems<Field>;
  readonly form?: string;
};
type Success = { readonly title: string; readonly message?: string | undefined };

type SheetFormOptions<Field extends string> = {
  readonly sheetId: keyof Sheets;
  readonly fields: readonly Field[];
  readonly failed: string;
};

function problemsOf<Field extends string>(
  error: unknown,
  known: readonly Field[],
): Problems<Field> {
  const fields: FieldProblems<Field> = {};
  const elsewhere: string[] = [];
  for (const [name, message] of Object.entries(fieldErrors(error))) {
    const field = known.find((candidate) => candidate === name);
    if (field) fields[field] = message;
    else elsewhere.push(`${name}: ${message}`);
  }
  if (elsewhere.length > 0) return { fields, form: elsewhere.join('\n') };
  return Object.keys(fields).length > 0 ? { fields } : { fields, form: failureMessage(error) };
}

export function useSheetForm<Field extends string>({
  sheetId,
  fields,
  failed,
}: SheetFormOptions<Field>) {
  const [problems, setProblems] = useState<Problems<Field>>({ fields: {} });
  const [busy, setBusy] = useState(false);
  const running = useRef(false);
  const open = useRef(false);

  useEffect(() => {
    open.current = true;
    return () => {
      open.current = false;
    };
  }, []);

  const finish = async (success: Success) => {
    if (open.current) await SheetManager.hide(sheetId);
    showToast(success);
  };

  const refuse = (error: unknown) => {
    if (open.current) setProblems(problemsOf(error, fields));
    else showToast({ title: failed, message: failureMessage(error), tone: 'error' });
  };

  return {
    problems: problems.fields,
    formProblem: problems.form,
    busy,
    report: (found: FieldProblems<Field>) => setProblems({ fields: found }),
    forget: (...changed: readonly Field[]) =>
      setProblems(({ fields: current }) => {
        const kept = { ...current };
        for (const field of changed) kept[field] = undefined;
        return { fields: kept };
      }),
    cancel: () => void SheetManager.hide(sheetId),
    save: async (work: () => Promise<Success>) => {
      if (running.current) return;
      running.current = true;
      setBusy(true);
      setProblems({ fields: {} });
      try {
        await work().then(finish, refuse);
      } finally {
        running.current = false;
        setBusy(false);
      }
    },
  };
}
