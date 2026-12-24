import { ChevronDown, ChevronUp, X } from '@tamagui/lucide-icons';
import { Button, Reveal } from '@tsynapse/ui';
import { useState } from 'react';
import { ScrollView } from 'react-native';
import { Text, XStack, YStack } from 'tamagui';

import { lineName } from '../sessions/steps/numbered-lines';
import { PlainText } from '../text/plain-text-view';

import type { LineComment } from './comment-store';
import { nameAndFolder } from './counts';

const tallest = 220;

type CommentStripProps = {
  readonly comments: readonly LineComment[];
  readonly onRemove: (comment: LineComment) => void;
};

type CommentRowProps = { readonly comment: LineComment; readonly onRemove: () => void };

function CommentRow({ comment, onRemove }: CommentRowProps) {
  const place = `${nameAndFolder(comment.path).name}, ${lineName(comment)}`;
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
      <Button
        look="ghost"
        aria-label={`Remove the comment on ${place}`}
        width={44}
        height={44}
        p={0}
        icon={<X size={18} />}
        onPress={onRemove}
      />
    </XStack>
  );
}

export function CommentStrip({ comments, onRemove }: CommentStripProps) {
  const [open, setOpen] = useState(false);
  const count = comments.length;
  const Chevron = open ? ChevronDown : ChevronUp;
  return (
    <Reveal open={count > 0} follows inGap="$2">
      <YStack>
        <Button
          look="ghost"
          px="$2"
          justify="flex-start"
          aria-expanded={open}
          iconAfter={<Chevron size={18} />}
          onPress={() => setOpen(!open)}
        >
          {`${count} ${count === 1 ? 'comment goes' : 'comments go'} with this message`}
        </Button>
        <Reveal open={open}>
          <ScrollView style={{ maxHeight: tallest }} keyboardShouldPersistTaps="handled">
            <YStack px="$2" gap="$2">
              {comments.map((comment) => (
                <CommentRow
                  key={`${comment.path}\n${comment.side}\n${comment.line}`}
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
