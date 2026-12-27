import { useShownItem } from '@/navigation/details/shown-item';

export function useShownAgents() {
  const requests = useShownItem('request');
  const changes = useShownItem('changes');
  const helper = useShownItem('helper').shown;
  const projects = useShownItem('project');
  const conversations = useShownItem('conversation');
  const pull = useShownItem('pull').shown;
  const pulls = useShownItem('pulls').shown;
  const chosen = useShownItem();
  const sessions = changes.shown ? changes : chosen;
  const projectKey = projects.shown && `project ${projects.shown}`;
  const helperKey = helper && chosen.shown && `helper ${chosen.shown} ${helper}`;
  const conversation = conversations.shown && `conversation ${conversations.shown}`;
  const pullKey = pull ? `pull ${pull.replace('/', ' ')}` : pulls && `pulls ${pulls}`;
  const details =
    requests.shown ?? projectKey ?? pullKey ?? helperKey ?? conversation ?? sessions.shown;
  return { requests, sessions, projects, conversations, details };
}

export type ShownAgents = ReturnType<typeof useShownAgents>;
