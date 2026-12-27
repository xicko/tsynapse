import { Redirect } from 'expo-router';

import { partOfAgents } from '@/features/agents/agent-routes';

export default function LimitsPage() {
  return <Redirect href={partOfAgents('limits')} />;
}
