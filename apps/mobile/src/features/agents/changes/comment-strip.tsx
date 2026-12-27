import { ChevronDown, ChevronUp, X } from '@tamagui/lucide-icons';
import { Button, IconButton, Reveal, scale } from '@tsynapse/ui';
import { useState } from 'react';
import { ScrollView } from 'react-native';
import { XStack, YStack } from 'tamagui';

import { PlainText } from '../text/plain-text-view';

import type { LineComment } from './comment-store';
import { placeOf } from './comment-text';
import { nameAndFolder } from './counts';

const tallest = scale.width.short;

type CommentStripProps = {
  readonly comments: readonly LineComment[];
  readonly onRemove: (comment: LineComment) => void;
};

type CommentRowProps = { readonly comment: LineComment; readonly onRemove: () => void };

function CommentRow({ comment, onRemove }: CommentRowProps) {
  const place = `${nameAndFolder(comment.path).name}, ${placeOf(comment)}`;
  return (
    <XStack items="center" gap="$2">
      <YStack flex={1} minW={0}>
        <PlainText fontSize="$1" color="$textMuted" numberOfLines={1}>
          {place}
        </PlainText>
        <PlainText fontSize="$2" numberOfLines={3}>
          {comment.note}
        </PlainText>
      </YStack>
      <IconButton
        label={`Remove the comment on ${place}`}
        icon={X}
        iconSize="$icon.standard"
        onPress={onRemove}
      />
    </XStack>
  );
}

export function CommentStrip({ comments, onRemove }: CommentStripProps) {
  const [open, setOpen] = useState(false);
  const count = comments.length;
  return (
    <Reveal open={count > 0} follows inGap="$2">
      <YStack>
        <Button
          look="ghost"
          px="$2"
          justify="flex-start"
          aria-expanded={open}
          iconAfter={<Chevron size={scale.icon.standard} />}
          onPress={() => setOpen(!open)}
        >
          {`${count} ${count === 1 ? 'comment goes' : 'comments go'} with this message`}
        </FoldHead>
        <Reveal open={open}>
          <ScrollView style={{ maxHeight: tallest }} keyboardShouldPersistTaps="handled">
            <YStack px="$2" gap="$2">
              {comments.map((comment) => (
                <CommentRow
                  key={[comment.path, comment.view, comment.side, comment.line].join('\n')}
                  comment={comment}
                  onRemove={() => onRemove(comment)}
                />
              ))}
            </YStack>
          </ScrollView>
        </Reveal>
      </YStack>
    </Reveal>
  );
}
