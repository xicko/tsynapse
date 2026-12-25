import { Group, Reveal, Row, Section } from '@tsynapse/ui';
import { View } from 'tamagui';

import { openProject } from '../open-agent';
import { revealHidden } from '../text/plain-text';

import { useHiddenProjects } from './project-queries';
import { countOf } from './project-words';

export function HiddenProjects() {
  const { data: projects = [] } = useHiddenProjects(true);
  return (
    <Reveal open={projects.length > 0}>
      <View pb="$4">
        <Section label="Hidden projects">
          <Group>
            {projects.map(({ id, name, workers, others, manager }) => (
              <Row
                key={id}
                title={revealHidden(name)}
                detail={countOf(workers.total + others.total + (manager ? 1 : 0), 'conversation')}
                onPress={() => openProject(id)}
              />
            ))}
          </Group>
        </Section>
      </View>
    </Reveal>
  );
}
