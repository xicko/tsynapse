import type { AgentPage } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';
import { ScrollView } from 'tamagui';

import { PageColumn, spaceBelow } from '@/components/page-column';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { QueryView } from '@/queries/query-view';

import { agentKeys } from '../keys';
import { AnswerText } from '../text/answer-text';

export function DocumentOfAgent({ page }: { readonly page: AgentPage }) {
  const { api } = useHub();
  const query = useQuery({
    queryKey: agentKeys.document(page.id),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-attachments/{attachmentId}/content', {
          params: { path: { attachmentId: page.id } },
          parseAs: 'text',
          signal,
        }),
      ),
    staleTime: Infinity,
  });
  return (
    <QueryView query={query} loading="Getting the document…" failed="Could not get the document">
      {(text) => (
        <ScrollView flex={1} bg="$background">
          <PageColumn kind="text" pt="$4" pb={spaceBelow}>
            <AnswerText whole what="document">
              {text}
            </AnswerText>
          </PageColumn>
        </ScrollView>
      )}
    </QueryView>
  );
}
