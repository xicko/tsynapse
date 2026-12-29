package danger

import (
	"slices"
	"strings"
)

type list []string

func names(text string) list {
	return strings.Fields(text)
}

func (l list) has(word string) bool {
	return slices.Contains(l, word)
}

type step struct {
	program string
	words   list
	kind    Kind
}

var (
	readsValues = names(`read mapfile readarray getopts printf vared`)
	speakers    = names(`echo printf`)

	becomingRoot = names(`sudo sudoedit doas su pkexec run0 runuser gosu`)
	shells       = names(`sh bash zsh dash ksh mksh ash fish`)
	runners      = names(`
		flock watch entr unbuffer script tsyn direnv dotenvx op npx bunx pnpx npm pnpm yarn bun bundle uv uvx poetry pipenv pipx
		php python python3 xvfb-run busybox toybox chroot systemd-run`)
	strictRunners = names(`env nohup time nice ionice chrt taskset setsid stdbuf timeout gtimeout caffeinate command builtin exec noglob nocorrect repeat`)
	others        = names(`eval source . ssh cd pushd git find gfind fd fdfind xargs gxargs parallel dd tee osascript systemctl init telinit`)
	startsForEach = names(`-x -X --exec --exec-batch`)
	removers      = names(`rm unlink shred srm rimraf`)
	databases     = names(`psql mysql mariadb sqlite3 duckdb cockroach clickhouse-client sqlcmd sqlplus usql pgcli mycli litecli`)
	documents     = names(`mongosh mongo`)
	containers    = names(`docker podman nerdctl docker-compose`)
	disks         = names(`fdisk sfdisk cfdisk gdisk sgdisk parted wipefs blkdiscard badblocks`)
	powers        = names(`shutdown reboot halt poweroff`)
	turningOff    = names(`poweroff reboot halt kexec suspend hibernate`)
	dropped       = names(`database schema table tablespace keyspace`)
	quietPlaces   = names(`/dev/null /dev/zero /dev/tty /dev/stdin /dev/stdout /dev/stderr`)

	valuesOfShell = names(`--rcfile --init-file`)
	valuesOfSSH   = names(`-B -b -c -D -E -e -F -I -i -J -L -l -m -O -o -p -Q -R -S -W -w`)
	valuesOfGit   = names(`-C -c --git-dir --work-tree --namespace --exec-path --config-env --super-prefix`)
	oldestInGit   = names(`.git`)
	allInGit      = names(`. ./ .. ../ :/ : * ./* ../*`)

	steps = []step{
		{"dropdb", nil, DropsData},
		{"redis-cli", names(`flushall`), DropsData},
		{"redis-cli", names(`flushdb`), DropsData},
		{"valkey-cli", names(`flushall`), DropsData},
		{"valkey-cli", names(`flushdb`), DropsData},
		{"mysqladmin", names(`drop`), DropsData},
		{"prisma", names(`migrate reset`), DropsData},
		{"prisma", names(`db push --force-reset`), DropsData},
		{"supabase", names(`db reset`), DropsData},
		{"rails", names(`db:drop`), DropsData},
		{"rails", names(`db:reset`), DropsData},
		{"rake", names(`db:drop`), DropsData},
		{"rake", names(`db:reset`), DropsData},
		{"artisan", names(`migrate:fresh`), DropsData},
		{"artisan", names(`db:wipe`), DropsData},
		{"manage.py", names(`flush`), DropsData},
		{"mix", names(`ecto.drop`), DropsData},
		{"mix", names(`ecto.reset`), DropsData},
		{"docker", names(`volume rm`), DropsData},
		{"docker", names(`volume remove`), DropsData},
		{"docker", names(`volume prune`), DropsData},
		{"docker", names(`down -v`), DropsData},
		{"docker", names(`down --volumes`), DropsData},
		{"docker", names(`prune --volumes`), DropsData},
		{"docker-compose", names(`down -v`), DropsData},
		{"docker-compose", names(`down --volumes`), DropsData},
		{"podman", names(`volume rm`), DropsData},
		{"podman", names(`volume prune`), DropsData},
		{"diskutil", names(`erasedisk`), WritesDisk},
		{"diskutil", names(`erasevolume`), WritesDisk},
		{"diskutil", names(`reformat`), WritesDisk},
		{"diskutil", names(`partitiondisk`), WritesDisk},
		{"diskutil", names(`zerodisk`), WritesDisk},
		{"diskutil", names(`randomdisk`), WritesDisk},
		{"diskutil", names(`secureerase`), WritesDisk},
		{"diskutil", names(`deletevolume`), WritesDisk},
		{"diskutil", names(`deletecontainer`), WritesDisk},
		{"launchctl", names(`reboot`), TurnsOff},
	}
)
