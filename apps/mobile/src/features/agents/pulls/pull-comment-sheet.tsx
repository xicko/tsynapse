import { t } from '@lingui/core/macro';
import { BottomSheet, scale, Text } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';

import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';
import { useDraft } from '@/drafts/use-draft';
import { openSheet } from '@/sheets/open-sheet';

import { MultilineField } from '../multiline-field';
import { useComputers } from '../use-computers';

import { useComment, type PullPlace } from './pull-changes';

const sheetId = 'pull-comment-sheet';
const commentLimit = 16_000;

type CommentRequest = PullPlace & { readonly isPublic: boolean };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'pull-comment-sheet': SheetDefinition<{ payload: CommentRequest }>;
  }
}

export function openPullComment(request: CommentRequest) {
  void openSheet(sheetId, request);
}

function CommentForm(request: CommentRequest) {
  const { projectId, number, nodeId, isPublic } = request;
  const computer = useComputers().nameOf(nodeId);
  const { text, setText, forgetIfStill } = useDraft(`pull-comment/${projectId}/${number}`);
  const { mutateAsync } = useComment(request);
  const form = useSheetForm({ sheetId, fields: ['text'], failed: t`The comment is not confirmed` });

  const send = () => {
    if (text.trim() === '') {
      form.report({ text: t`Write something first.` });
      return;
    }
    void form.save(async () => {
      await mutateAsync(text);
      forgetIfStill(text);
      return { title: t`The comment is on #${number}` };
    });
  };

  return (
    <>
      <MultilineField
        isDraft
        label={t`Comment`}
        value={text}
        onChangeText={setText}
        onSubmit={send}
        error={form.problems.text}
        maxLength={commentLimit}
        minH={scale.size[9]}
        mostLines={10}
      />
      <Text fontSize="$2" color="$textMuted">
        {[
          t`It is sent to GitHub with the account of ${computer}.`,
          isPublic && t`Everybody can read it there.`,
        ]
          .filter(Boolean)
          .join(' ')}
      </Text>
      <FormButtons
        submitLabel={t`Send`}
        icon="send"
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={send}
      />
    </>
  );
}

export function PullCommentSheet({ payload }: SheetProps<'pull-comment-sheet'>) {
  const number = payload?.number ?? '';
  return (
    <BottomSheet id={sheetId} title={t`Comment on #${number}`}>
      {payload ? <CommentForm {...payload} /> : null}
    </BottomSheet>
  );
}
