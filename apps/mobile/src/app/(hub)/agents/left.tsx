import { Redirect } from 'expo-router';

import { partOfAgents } from '@/features/agents/agent-routes';

export default function LeftPage() {
  return <Redirect href={partOfAgents('left')} />;
}
