package projects

import (
	"maps"
	"os"
	"slices"

	"go.yaml.in/yaml/v3"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func services(root *os.Root) group {
	var file struct {
		Services map[string]yaml.Node `yaml:"services"`
	}
	content := firstOf(root, "compose.yaml", "compose.yml", "docker-compose.yaml", "docker-compose.yml")
	if content == nil || yaml.Unmarshal(content, &file) != nil || len(file.Services) == 0 {
		return group{}
	}
	found := group{program: "docker", tasks: []nodelink.ProjectTask{
		{Name: "start all", Line: "docker compose up -d"},
		{Name: "stop all", Line: "docker compose stop"},
	}}
	for _, name := range slices.Sorted(maps.Keys(file.Services)) {
		if plainName.MatchString(name) {
			found.tasks = append(found.tasks, nodelink.ProjectTask{Name: "restart " + name, Line: "docker compose restart " + name})
		}
	}
	return found
}
