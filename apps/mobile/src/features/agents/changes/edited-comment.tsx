import { useState } from 'react';

import { CommentForm } from './comment-form';
import { isSameLine } from './comment-store';
import type { useComments } from './use-comments';

type EditedCommentProps = Omit<
  Parameters<typeof CommentForm>[0],
  'before' | 'onSave' | 'onRemove'
> & {
  readonly comments: Pick<ReturnType<typeof useComments>, 'comments' | 'put' | 'remove'>;
};

export function EditedComment({ comments, ...form }: EditedCommentProps) {
  const { picked, onClose } = form;
  const [before] = useState(() => comments.comments.find((known) => isSameLine(known, picked)));
  return (
    <CommentForm
      {...form}
      before={before}
      onSave={(comment, instead) => {
        comments.put(comment, instead);
        onClose();
      }}
      onRemove={(comment) => {
        comments.remove(comment);
        onClose();
      }}
    />
  );
}
