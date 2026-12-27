import { Redirect } from 'expo-router';

import { partOfAgents } from '@/features/agents/agent-routes';

export default function LoadPage() {
  return <Redirect href={partOfAgents('load')} />;
}
