import { Send } from '@tamagui/lucide-icons';
import { BottomSheet, scale } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { Text } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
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
  const { nameOf } = useComputers();
  const { text, setText, forgetIfStill } = useDraft(`pull-comment/${projectId}/${number}`);
  const { mutateAsync } = useComment(request);
  const form = useSheetForm({ sheetId, fields: ['text'], failed: 'The comment is not confirmed' });

  const send = () => {
    if (text.trim() === '') {
      form.report({ text: 'Write something first.' });
      return;
    }
    void form.save(async () => {
      await mutateAsync(text);
      forgetIfStill(text);
      return { title: `The comment is on #${number}` };
    });
  };

  return (
    <>
      <SheetScroll>
        <MultilineField
          label="Comment"
          value={text}
          onChangeText={setText}
          onSubmit={send}
          error={form.problems.text}
          maxLength={commentLimit}
          minH={scale.size[9]}
          tallest={240}
        />
        <Text fontSize="$2" color="$textMuted">
          {`It goes to GitHub under the login of ${nameOf(nodeId)}.${isPublic ? ' Everybody can read it there.' : ''}`}
        </Text>
      </SheetScroll>
      <FormButtons
        submitLabel="Send"
        icon={Send}
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={send}
      />
    </>
  );
}

export function PullCommentSheet({ payload }: SheetProps<'pull-comment-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={`Comment on #${payload?.number ?? ''}`}>
      {payload ? <CommentForm {...payload} /> : null}
    </BottomSheet>
  );
}
