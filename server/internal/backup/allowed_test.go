package backup

import (
	"bytes"
	"slices"
	"testing"
	"time"
)

func TestARestoreAsksAgainBeforeSavedCommandsRun(t *testing.T) {
	t.Parallel()
	source, target := newPlace(t), newEmptyPlace(t)
	source.fill(t)
	for _, statement := range []string{
		`INSERT INTO nodes (id, name, version, os, arch, capabilities, connected_at, removed_at) VALUES
			('nDESK2CNTRL', 'desk.example.ts.net', '1', 'linux', 'amd64', '{agent,terminal}', now(), NULL),
			('nATTIC3CNTRL', 'attic.example.ts.net', '1', 'linux', 'amd64', '{terminal}', now(), now())`,
		`INSERT INTO node_grants (node_id, capability, granted_by_login, granted_by_device, granted_by_name, granted_at)
			SELECT id, capability, 'me@example.com', 'nPHONE1CNTRL', 'phone', now() FROM nodes, unnest(capabilities) AS capability`,
		"INSERT INTO test_phones (device_id, allowed_at, allowed_by_login, allowed_by_name) VALUES ('nPHONE1CNTRL', now(), 'me@example.com', 'phone')",
		`INSERT INTO jobs (name, kind, schedule, time_zone, parameters, enabled, created_at, updated_at, allowed_at, allowed_by)
			SELECT name, kind, '', 'UTC', '{}', true, now(), now(), allowed_at, 'phone'
			FROM (VALUES ('allowed', 'command', now()), ('waits', 'command', NULL), ('a reminder', 'reminder', now())) AS job (name, kind, allowed_at)`,
		`INSERT INTO agent_approval_rules (id, key, node_id, line, repository, main, folder, policy, made_by, made_at)
			VALUES ('0197c0de-0000-7000-8000-0000000000bb', 'a key', 'nDESK2CNTRL', 'pnpm test', '', '/srv/code', '.', 'ask', 'phone', now())`,
		`INSERT INTO agent_approvals (id, session_id, tool, summary, status, created_at, expires_at, kept_answer)
			SELECT gen_random_uuid(), '0197c0de-0000-7000-8000-0000000000aa', 'Bash', decision, 'pending', now(), now() + interval '1 day', jsonb_build_object('decision', decision)
			FROM unnest('{allow,deny}'::text[]) AS decision`,
		"UPDATE settings SET computers_approve = true",
		`INSERT INTO consents (login, device_id, device_name, digest, says, detail, lasts_seconds, created_at, pushed_at, expires_at, allowed)
			VALUES ('me@example.com', 'nDESK2CNTRL', 'desk', '\x00', '{}', '', 3600, now(), now(), now() + interval '1 hour', true)`,
	} {
		source.run(t, statement)
	}
	var output bytes.Buffer
	if _, err := Save(t.Context(), source.Place, &output, "1.2.3", savedAt); err != nil {
		t.Fatal(err)
	}
	before := time.Now()
	restored, err := Restore(t.Context(), target.Place, &output, Options{})
	if err != nil {
		t.Fatal(err)
	}

	allowed := restored.Allowed
	if allowed.Commands != 1 || allowed.Rules != 1 || !slices.Equal(allowed.Phones, []string{"phone.example.ts.net"}) {
		t.Errorf("the restore told %+v", allowed)
	}
	if computers := allowed.Computers; len(computers) != 1 || computers[0].Name != "desk.example.ts.net" || !slices.Equal(computers[0].Capabilities, []string{"agent", "terminal"}) {
		t.Errorf("the restore named the computers %+v", computers)
	}
	for question, want := range map[string][]string{
		"SELECT name FROM jobs WHERE allowed_at IS NOT NULL":                                              {"a reminder"},
		"SELECT device_id FROM consents WHERE allowed":                                                    nil,
		"SELECT id::text FROM settings WHERE computers_approve":                                           nil,
		"SELECT line FROM agent_approval_rules WHERE off_since IS NULL":                                   nil,
		"SELECT summary FROM agent_approvals WHERE kept_answer IS NOT NULL":                               {"deny"},
		"SELECT restored_from::text FROM backup_settings WHERE restored_from <> '2026-12-22 09:30:00+00'": nil,
	} {
		if got := target.list(t, question); !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", question, got, want)
		}
	}
	var noted time.Time
	if err := target.pool.QueryRow(t.Context(), "SELECT restored_at FROM backup_settings").Scan(&noted); err != nil || noted.Before(before.Truncate(time.Microsecond)) {
		t.Errorf("the restore was noted at %v, %v", noted, err)
	}
}
