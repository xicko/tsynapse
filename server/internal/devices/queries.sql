-- name: ListDevices :many
SELECT sqlc.embed(devices),
    coalesce(device_configs.battery_sync_enabled, true)::boolean AS battery_sync_enabled,
    coalesce(device_configs.alerts_enabled, true)::boolean AS alerts_enabled,
    device_configs.mac_address,
    device_configs.adb_port,
    device_configs.name AS own_name,
    coalesce(device_configs.agent_use, 'ask')::text AS agent_use,
    device_configs.always_on,
    coalesce(device_configs.character, '')::text AS character,
    coalesce(device_configs.language, '')::text AS language,
    device_batteries.level AS battery_level,
    device_batteries.charging AS battery_charging,
    device_batteries.holding AS battery_holding,
    device_batteries.measured_at AS battery_measured_at,
    device_phone_states.free_bytes AS phone_free_bytes,
    device_phone_states.total_bytes AS phone_total_bytes,
    device_phone_states.started_at AS phone_started_at,
    device_phone_states.measured_at AS phone_measured_at,
    device_wakes.attempted_at AS wake_started_at,
    device_wakes.finished_at AS wake_finished_at,
    coalesce(device_wakes.came_online, false)::boolean AS wake_came_online,
    coalesce(device_wakes.sure, false)::boolean AS wake_sure,
    device_adb_ports.port AS found_adb_port,
    device_adb_ports.source AS found_adb_source,
    coalesce(device_adb_ports.wireless_debugging, false)::boolean AS found_adb_wireless,
    device_adb_ports.found_at AS found_adb_at,
    device_facts.kind AS fact_kind,
    device_facts.model AS fact_model,
    device_facts.system AS fact_system,
    device_facts.chosen_name AS fact_chosen_name,
    device_facts.app_version AS fact_app_version,
    coalesce(device_facts.receives_files, false)::boolean AS receives_files,
    coalesce(device_facts.receives_copies, false)::boolean AS receives_copies,
    coalesce(device_facts.receives_chats, false)::boolean AS receives_chats,
    coalesce(device_facts.fetches_straight, false)::boolean AS fetches_straight,
    device_places.place_id,
    device_places.address AS place_address,
    device_places.seen_at AS place_seen_at,
    places.name AS place_name,
    coalesce(places.is_home, false)::boolean AS place_is_home,
    coalesce(places.home_chosen, false)::boolean AS place_home_chosen
FROM devices
LEFT JOIN device_configs ON device_configs.device_id = devices.id
LEFT JOIN device_batteries ON device_batteries.device_id = devices.id
LEFT JOIN device_phone_states ON device_phone_states.device_id = devices.id
LEFT JOIN device_wakes ON device_wakes.device_id = devices.id
LEFT JOIN device_adb_ports ON device_adb_ports.device_id = devices.id
LEFT JOIN device_facts ON device_facts.device_id = devices.id
LEFT JOIN device_places ON device_places.device_id = devices.id
LEFT JOIN places ON places.id = device_places.place_id
WHERE devices.removed_at IS NULL
ORDER BY devices.name, devices.id;

-- name: ListKnownDevices :many
SELECT * FROM devices WHERE removed_at IS NULL ORDER BY name, id;

-- name: GetDevice :one
SELECT sqlc.embed(devices),
    coalesce(device_configs.battery_sync_enabled, true)::boolean AS battery_sync_enabled,
    coalesce(device_configs.alerts_enabled, true)::boolean AS alerts_enabled,
    device_configs.mac_address,
    device_configs.adb_port,
    device_configs.name AS own_name,
    coalesce(device_configs.agent_use, 'ask')::text AS agent_use,
    device_configs.always_on,
    coalesce(device_configs.character, '')::text AS character,
    coalesce(device_configs.language, '')::text AS language,
    device_batteries.level AS battery_level,
    device_batteries.charging AS battery_charging,
    device_batteries.holding AS battery_holding,
    device_batteries.measured_at AS battery_measured_at,
    device_phone_states.free_bytes AS phone_free_bytes,
    device_phone_states.total_bytes AS phone_total_bytes,
    device_phone_states.started_at AS phone_started_at,
    device_phone_states.measured_at AS phone_measured_at,
    device_wakes.attempted_at AS wake_started_at,
    device_wakes.finished_at AS wake_finished_at,
    coalesce(device_wakes.came_online, false)::boolean AS wake_came_online,
    coalesce(device_wakes.sure, false)::boolean AS wake_sure,
    device_adb_ports.port AS found_adb_port,
    device_adb_ports.source AS found_adb_source,
    coalesce(device_adb_ports.wireless_debugging, false)::boolean AS found_adb_wireless,
    device_adb_ports.found_at AS found_adb_at,
    device_facts.kind AS fact_kind,
    device_facts.model AS fact_model,
    device_facts.system AS fact_system,
    device_facts.chosen_name AS fact_chosen_name,
    device_facts.app_version AS fact_app_version,
    coalesce(device_facts.receives_files, false)::boolean AS receives_files,
    coalesce(device_facts.receives_copies, false)::boolean AS receives_copies,
    coalesce(device_facts.receives_chats, false)::boolean AS receives_chats,
    coalesce(device_facts.fetches_straight, false)::boolean AS fetches_straight,
    device_places.place_id,
    device_places.address AS place_address,
    device_places.seen_at AS place_seen_at,
    places.name AS place_name,
    coalesce(places.is_home, false)::boolean AS place_is_home,
    coalesce(places.home_chosen, false)::boolean AS place_home_chosen
FROM devices
LEFT JOIN device_configs ON device_configs.device_id = devices.id
LEFT JOIN device_batteries ON device_batteries.device_id = devices.id
LEFT JOIN device_phone_states ON device_phone_states.device_id = devices.id
LEFT JOIN device_wakes ON device_wakes.device_id = devices.id
LEFT JOIN device_adb_ports ON device_adb_ports.device_id = devices.id
LEFT JOIN device_facts ON device_facts.device_id = devices.id
LEFT JOIN device_places ON device_places.device_id = devices.id
LEFT JOIN places ON places.id = device_places.place_id
WHERE devices.id = @id AND devices.removed_at IS NULL;

-- name: ListSyncedDevices :many
SELECT * FROM devices WHERE removed_at IS NULL;

-- name: ListNames :many
SELECT devices.id, devices.name, noted_names.name AS noted_name, (devices.removed_at IS NULL)::boolean AS is_present
FROM devices
LEFT JOIN noted_names ON noted_names.device_id = devices.id
ORDER BY devices.synced_at, devices.id;

-- name: MarkNamesNoted :exec
INSERT INTO noted_names (device_id, name)
SELECT devices.id, devices.name
FROM devices
LEFT JOIN noted_names ON noted_names.device_id = devices.id
WHERE noted_names.name IS DISTINCT FROM devices.name
ON CONFLICT (device_id) DO UPDATE SET name = excluded.name;

-- name: FindDeviceAt :one
SELECT devices.id
FROM devices
LEFT JOIN device_places ON device_places.device_id = devices.id
WHERE devices.removed_at IS NULL
    AND (
        @address::inet = ANY(devices.addresses)
        OR (
            (devices.online OR devices.last_seen_at >= @at::timestamptz)
            AND device_places.address = @address
            AND device_places.place_id = (SELECT own.place_id FROM device_places AS own WHERE own.device_id = @seen_by)
        )
    )
ORDER BY @address = ANY(devices.addresses) DESC, devices.id
LIMIT 1;

-- name: StoreDevice :exec
INSERT INTO devices (id, name, hostname, os, owner_login, addresses, tags, online, last_seen_at, key_expires_at, key_expired, joined_at, is_exit_node, offered_networks, first_synced_at, synced_at)
VALUES (@id, @name, @hostname, @os, @owner_login, @addresses, @tags, @online, @last_seen_at, @key_expires_at, @key_expired, @joined_at, @is_exit_node, @offered_networks, @synced_at, @synced_at)
ON CONFLICT (id) DO UPDATE
SET name = excluded.name,
    hostname = excluded.hostname,
    os = excluded.os,
    owner_login = excluded.owner_login,
    addresses = excluded.addresses,
    tags = excluded.tags,
    online = excluded.online,
    last_seen_at = coalesce(excluded.last_seen_at, devices.last_seen_at),
    key_expires_at = excluded.key_expires_at,
    key_expired = excluded.key_expired,
    joined_at = excluded.joined_at,
    is_exit_node = excluded.is_exit_node,
    offered_networks = excluded.offered_networks,
    synced_at = excluded.synced_at,
    removed_at = NULL;

-- name: RemoveDevices :exec
UPDATE devices SET online = false, removed_at = @removed_at::timestamptz
WHERE id = ANY(@ids::text[]) AND removed_at IS NULL;

-- name: MarkDevicesSynced :exec
UPDATE devices
SET synced_at = @synced_at,
    last_seen_at = CASE WHEN online THEN @synced_at ELSE last_seen_at END
WHERE removed_at IS NULL;

-- name: ListDevicesWithoutAccess :many
SELECT id FROM devices WHERE access_taken_at IS NOT NULL;

-- name: SetAccess :exec
UPDATE devices SET access_taken_at = sqlc.narg('taken_at'), access_taken_by = @taken_by WHERE id = @id;

-- name: AskForLock :exec
UPDATE devices
SET lock_asked_at = @asked_at, lock_asked_by = @asked_by, lock_answered_at = NULL, app_is_locked = false
WHERE id = @id;

-- name: AnswerLock :execrows
UPDATE devices
SET lock_answered_at = @answered_at, app_is_locked = @is_locked
WHERE id = @id AND lock_asked_at IS NOT NULL;

-- name: MarkDevicesUsingHub :exec
UPDATE devices SET uses_hub = true WHERE id = ANY(@ids::text[]) AND NOT uses_hub;

-- name: LockDevice :execrows
SELECT id FROM devices WHERE id = @id AND removed_at IS NULL FOR NO KEY UPDATE;

-- name: StoreDeviceConfig :exec
INSERT INTO device_configs (device_id, battery_sync_enabled, alerts_enabled, mac_address, adb_port, name, agent_use, always_on, character, language)
VALUES (@device_id, @battery_sync_enabled, @alerts_enabled, @mac_address, @adb_port, @name, @agent_use, @always_on, @character, @language)
ON CONFLICT (device_id) DO UPDATE
SET battery_sync_enabled = excluded.battery_sync_enabled,
    alerts_enabled = excluded.alerts_enabled,
    mac_address = excluded.mac_address,
    adb_port = excluded.adb_port,
    name = excluded.name,
    agent_use = excluded.agent_use,
    always_on = excluded.always_on,
    character = excluded.character,
    language = excluded.language,
    updated_at = now();

-- name: ListCharacters :many
SELECT devices.id,
    (devices.removed_at IS NULL)::boolean AS present,
    coalesce(device_configs.character, '')::text AS character
FROM devices
LEFT JOIN device_configs ON device_configs.device_id = devices.id
ORDER BY devices.first_synced_at, devices.id;

-- name: GiveCharacter :exec
INSERT INTO device_configs (device_id, character)
VALUES (@device_id, @character)
ON CONFLICT (device_id) DO UPDATE
SET character = excluded.character
WHERE device_configs.character = '';

-- name: StoreBattery :execrows
INSERT INTO device_batteries (device_id, level, charging, holding, measured_at)
SELECT devices.id, @level, @charging, @holding, @measured_at
FROM devices
LEFT JOIN device_configs ON device_configs.device_id = devices.id
WHERE devices.id = @device_id
    AND devices.removed_at IS NULL
    AND coalesce(device_configs.battery_sync_enabled, true)
ON CONFLICT (device_id) DO UPDATE
SET level = excluded.level,
    charging = excluded.charging,
    holding = excluded.holding,
    measured_at = excluded.measured_at
WHERE excluded.measured_at >= device_batteries.measured_at
    AND (excluded.level, excluded.charging, excluded.holding, excluded.measured_at)
        IS DISTINCT FROM (device_batteries.level, device_batteries.charging, device_batteries.holding, device_batteries.measured_at);

-- name: StorePhoneState :execrows
INSERT INTO device_phone_states (device_id, free_bytes, total_bytes, started_at, measured_at)
SELECT devices.id, @free_bytes, @total_bytes, @started_at, @measured_at
FROM devices
WHERE devices.id = @device_id AND devices.removed_at IS NULL
ON CONFLICT (device_id) DO UPDATE
SET free_bytes = excluded.free_bytes,
    total_bytes = excluded.total_bytes,
    started_at = excluded.started_at,
    measured_at = excluded.measured_at;

-- name: KeepBatteryLevel :exec
WITH latest AS (
    SELECT kept.level, kept.charging, kept.holding
    FROM device_battery_levels AS kept
    WHERE kept.device_id = @device_id AND kept.minute > @repeat_after
    ORDER BY kept.minute DESC
    LIMIT 1
)
INSERT INTO device_battery_levels (device_id, minute, level, charging, holding)
SELECT @device_id, @minute, @level, @charging, @holding
WHERE NOT EXISTS (
    SELECT 1 FROM latest
    WHERE latest.level = @level AND latest.charging = @charging AND latest.holding = @holding
)
ON CONFLICT (device_id, minute) DO UPDATE
SET level = excluded.level, charging = excluded.charging, holding = excluded.holding;

-- name: ForgetOldBatteryLevels :exec
DELETE FROM device_battery_levels WHERE minute < @kept_from;

-- name: ForgetBatteryLevels :exec
DELETE FROM device_battery_levels WHERE device_id = @device_id;

-- name: ListBatteryLevels :many
SELECT minute, level, charging, holding
FROM device_battery_levels
WHERE device_id = @device_id AND minute > @after AND minute <= @until
ORDER BY minute;

-- name: ClaimWake :execrows
INSERT INTO device_wakes (device_id, attempted_at)
VALUES (@device_id, @attempted_at)
ON CONFLICT (device_id) DO UPDATE
SET attempted_at = excluded.attempted_at,
    finished_at = NULL,
    came_online = false,
    sure = false
WHERE device_wakes.attempted_at <= @rested_at;

-- name: ReleaseWake :exec
DELETE FROM device_wakes WHERE device_id = @device_id AND attempted_at = @attempted_at;

-- name: MarkWakeSure :exec
UPDATE device_wakes SET sure = true
WHERE device_id = @device_id AND attempted_at = @attempted_at;

-- name: ListOpenWakes :many
SELECT * FROM device_wakes WHERE finished_at IS NULL ORDER BY attempted_at;

-- name: FinishWake :execrows
UPDATE device_wakes SET finished_at = @finished_at::timestamptz, came_online = @came_online
WHERE device_id = @device_id AND attempted_at = @attempted_at AND finished_at IS NULL;

-- name: ListCards :many
SELECT * FROM device_cards
WHERE @device_id::text = '' OR device_id = @device_id::text
ORDER BY device_id, source = 'computer' DESC, medium = 'wired' DESC, router_mac_address IS NOT NULL DESC, last_seen_at DESC, mac_address;

-- name: StoreCard :exec
INSERT INTO device_cards (device_id, mac_address, source, name, medium, network, address, router_mac_address, last_seen_at)
VALUES (@device_id, @mac_address, @source, @name, @medium, @network, @address, @router_mac_address, @last_seen_at)
ON CONFLICT (device_id, mac_address) DO UPDATE
SET source = excluded.source,
    name = excluded.name,
    medium = excluded.medium,
    network = excluded.network,
    address = excluded.address,
    router_mac_address = coalesce(excluded.router_mac_address, CASE
        WHEN device_cards.network = excluded.network THEN device_cards.router_mac_address
    END),
    last_seen_at = excluded.last_seen_at;

-- name: ListEarlierInstallations :many
SELECT earlier.id
FROM devices AS present
JOIN devices AS earlier
    ON earlier.id <> present.id
    AND earlier.os = present.os
    AND earlier.owner_login = present.owner_login
    AND earlier.tags = present.tags
    AND earlier.first_synced_at <= present.first_synced_at
    AND coalesce(earlier.last_seen_at, earlier.first_synced_at) <= present.first_synced_at + interval '10 minutes'
    AND NOT earlier.online
JOIN device_cards ON device_cards.device_id = earlier.id AND device_cards.source = 'computer'
WHERE present.id = @device_id
GROUP BY earlier.id
HAVING bool_and(device_cards.mac_address = ANY(@mac_addresses::macaddr[]))
LIMIT 2;

-- name: TakeOverConfig :execrows
INSERT INTO device_configs (device_id, battery_sync_enabled, alerts_enabled, mac_address, adb_port, name, always_on)
SELECT @device_id, before.battery_sync_enabled, before.alerts_enabled, before.mac_address, before.adb_port, before.name, before.always_on
FROM device_configs AS before
WHERE before.device_id = @earlier_id
ON CONFLICT (device_id) DO UPDATE
SET battery_sync_enabled = excluded.battery_sync_enabled,
    alerts_enabled = excluded.alerts_enabled,
    mac_address = excluded.mac_address,
    adb_port = excluded.adb_port,
    name = excluded.name,
    always_on = excluded.always_on,
    updated_at = now()
WHERE device_configs.battery_sync_enabled
    AND device_configs.alerts_enabled
    AND device_configs.mac_address IS NULL
    AND device_configs.adb_port IS NULL
    AND device_configs.name IS NULL
    AND device_configs.always_on IS NULL;

-- name: ForgetCards :exec
DELETE FROM device_cards
WHERE device_cards.device_id = @device_id
    AND (
        device_cards.last_seen_at < @forgotten_at
        OR (device_cards.source = 'neighbour' AND EXISTS (
            SELECT 1 FROM device_cards AS own
            WHERE own.device_id = @device_id AND own.source = 'computer'
        ))
        OR (device_cards.source = 'computer' AND device_cards.mac_address NOT IN (
            SELECT kept.mac_address FROM device_cards AS kept
            WHERE kept.device_id = @device_id AND kept.source = 'computer'
            ORDER BY kept.last_seen_at DESC, kept.mac_address
            LIMIT @kept
        ))
    );

-- name: ListWakeReadiness :many
SELECT * FROM device_wake_readiness;

-- name: StoreWakeReadiness :one
WITH before AS (
    SELECT checks FROM device_wake_readiness WHERE device_id = @device_id
)
INSERT INTO device_wake_readiness AS stored (device_id, checks, read_at)
SELECT devices.id, @checks, @read_at FROM devices WHERE devices.id = @device_id AND devices.removed_at IS NULL
ON CONFLICT (device_id) DO UPDATE
SET checks = excluded.checks,
    read_at = excluded.read_at
RETURNING ((SELECT before.checks FROM before) IS DISTINCT FROM stored.checks)::boolean AS is_changed;

-- name: StoreADBPort :execrows
INSERT INTO device_adb_ports (device_id, port, source, wireless_debugging, found_at)
VALUES (@device_id, @port, @source, @wireless_debugging, @found_at)
ON CONFLICT (device_id) DO UPDATE
SET port = excluded.port,
    source = excluded.source,
    wireless_debugging = excluded.wireless_debugging,
    found_at = excluded.found_at
WHERE (excluded.source = 'device' OR device_adb_ports.source = 'hub')
    AND (excluded.port, excluded.source, excluded.wireless_debugging)
        IS DISTINCT FROM (device_adb_ports.port, device_adb_ports.source, device_adb_ports.wireless_debugging);

-- name: ForgetADBPort :execrows
DELETE FROM device_adb_ports WHERE device_id = @device_id AND source = @source;

-- name: NoteWirelessDebugging :execrows
WITH noted AS (
    SELECT @is_off::boolean AND EXISTS (SELECT 1 FROM device_adb_grants WHERE device_id = @id) AS is_off
)
UPDATE devices SET wireless_debugging_is_off = noted.is_off,
    wireless_debugging_may_be_on = noted.is_off AND @may_be_on::boolean
FROM noted
WHERE devices.id = @id
    AND (devices.wireless_debugging_is_off, devices.wireless_debugging_may_be_on)
        IS DISTINCT FROM (noted.is_off, noted.is_off AND @may_be_on::boolean);

-- name: ForgetTypedADBPort :execrows
UPDATE device_configs SET adb_port = NULL, updated_at = now()
WHERE device_id = @device_id AND adb_port = @port::integer;

-- name: GetHubID :one
SELECT id FROM hub_identity;

-- name: StoreFacts :execrows
INSERT INTO device_facts (device_id, kind, model, system, chosen_name, app_version, receives_files, receives_copies, receives_chats, fetches_straight, reported_at)
VALUES (@device_id, @kind, @model, @system, @chosen_name, @app_version, @receives_files, @receives_copies, @receives_chats, @fetches_straight, @reported_at)
ON CONFLICT (device_id) DO UPDATE
SET kind = excluded.kind,
    model = excluded.model,
    system = excluded.system,
    chosen_name = excluded.chosen_name,
    app_version = excluded.app_version,
    receives_files = excluded.receives_files,
    receives_copies = excluded.receives_copies,
    receives_chats = excluded.receives_chats,
    fetches_straight = excluded.fetches_straight,
    reported_at = excluded.reported_at
WHERE (excluded.kind, excluded.model, excluded.system, excluded.chosen_name, excluded.app_version, excluded.receives_files, excluded.receives_copies, excluded.receives_chats, excluded.fetches_straight)
    IS DISTINCT FROM (device_facts.kind, device_facts.model, device_facts.system, device_facts.chosen_name, device_facts.app_version, device_facts.receives_files, device_facts.receives_copies, device_facts.receives_chats, device_facts.fetches_straight);

-- name: ListPlaces :many
SELECT * FROM device_places ORDER BY device_id;

-- name: ListBeside :many
SELECT beside.device_id
FROM device_places AS own
JOIN device_places AS beside ON beside.place_id = own.place_id AND beside.device_id <> own.device_id
WHERE own.device_id = @device_id
ORDER BY beside.device_id;

-- name: StorePlace :exec
INSERT INTO device_places (device_id, place_id, address, seen_at)
VALUES (@device_id, @place_id, @address, @seen_at)
ON CONFLICT (device_id) DO UPDATE
SET place_id = excluded.place_id,
    address = excluded.address,
    seen_at = excluded.seen_at;

-- name: ForgetPlaces :exec
DELETE FROM device_places
USING devices
WHERE devices.id = device_places.device_id
    AND (
        devices.id = ANY(@ids::text[])
        OR devices.removed_at IS NOT NULL
        OR (NOT devices.online AND device_places.seen_at < @forgotten_at)
    );

-- name: ListKeptPlaces :many
SELECT * FROM places ORDER BY id;

-- name: ListAtPlaces :many
SELECT device_places.place_id, devices.id AS device_id, devices.os
FROM device_places
JOIN devices ON devices.id = device_places.device_id
LEFT JOIN devices AS hub ON hub.id = @hub_device
WHERE devices.removed_at IS NULL
    AND (devices.owner_login = '' OR coalesce(hub.owner_login, '') IN ('', devices.owner_login))
ORDER BY device_places.place_id, devices.id;

-- name: ListPlaceAddresses :many
SELECT * FROM place_addresses ORDER BY place_id, device_id;

-- name: RememberPlaceAddresses :exec
INSERT INTO place_addresses (place_id, device_id, address)
SELECT device_places.place_id, device_places.device_id, device_places.address
FROM device_places
JOIN places ON places.id = device_places.place_id
ON CONFLICT (place_id, device_id) DO UPDATE
SET address = excluded.address
WHERE place_addresses.address <> excluded.address;

-- name: ForgetPlaceAddresses :exec
DELETE FROM place_addresses
USING devices
WHERE devices.id = place_addresses.device_id AND (devices.removed_at IS NOT NULL OR devices.id = ANY(@ids::text[]));

-- name: MarkEmptyPlaces :exec
UPDATE places
SET empty_since = CASE WHEN places.empty_since IS NULL THEN @now::timestamptz END
WHERE (places.empty_since IS NULL) <> EXISTS (SELECT 1 FROM device_places WHERE device_places.place_id = places.id);

-- name: ForgetKeptPlaces :exec
DELETE FROM places
WHERE empty_since < @forgotten_at::timestamptz
    OR (NOT is_home AND NOT home_chosen AND name IS NULL);

-- name: LeaveFoundHome :exec
UPDATE places SET is_home = false WHERE is_home AND NOT home_chosen;

-- name: StoreFoundHome :execrows
INSERT INTO places (id, is_home)
VALUES (@id, true)
ON CONFLICT (id) DO UPDATE
SET is_home = true
WHERE NOT places.home_chosen;

-- name: StorePlaceName :exec
INSERT INTO places (id, name)
VALUES (@id, @name)
ON CONFLICT (id) DO UPDATE
SET name = excluded.name;

-- name: StoreChosenHome :exec
INSERT INTO places (id, is_home, home_chosen)
VALUES (@id, @is_home, @home_chosen)
ON CONFLICT (id) DO UPDATE
SET is_home = excluded.is_home,
    home_chosen = excluded.home_chosen;

-- name: ListWhereabouts :many
SELECT devices.id AS device_id,
    devices.os,
    devices.online,
    devices.last_seen_at,
    device_places.place_id,
    device_places.address,
    coalesce(places.is_home, false)::boolean AS is_home,
    coalesce(device_facts.kind, '')::text AS kind,
    (devices.owner_login = '' OR coalesce(hub.owner_login, '') IN ('', devices.owner_login))::boolean AS is_own,
    EXISTS (
        SELECT 1
        FROM place_addresses
        JOIN places AS homes ON homes.id = place_addresses.place_id AND homes.is_home
        WHERE place_addresses.device_id = devices.id AND place_addresses.address = device_places.address
    ) AS has_home_address
FROM devices
LEFT JOIN device_places ON device_places.device_id = devices.id
LEFT JOIN places ON places.id = device_places.place_id
LEFT JOIN device_facts ON device_facts.device_id = devices.id
LEFT JOIN devices AS hub ON hub.id = @hub_device
WHERE devices.removed_at IS NULL
ORDER BY devices.id;

-- name: ListPresence :many
SELECT * FROM device_presence ORDER BY device_id;

-- name: StorePresence :exec
INSERT INTO device_presence (device_id, state, since)
VALUES (@device_id, @state, @since)
ON CONFLICT (device_id) DO UPDATE
SET state = excluded.state,
    since = excluded.since;

-- name: GetCarriedDevice :one
SELECT sqlc.embed(devices), sqlc.embed(device_presence)
FROM device_presence
JOIN devices ON devices.id = device_presence.device_id
WHERE device_presence.is_carried AND devices.removed_at IS NULL;

-- name: LeaveCarriedDevice :exec
UPDATE device_presence SET is_carried = false, is_chosen = false WHERE is_carried;

-- name: StoreCarriedDevice :exec
INSERT INTO device_presence (device_id, state, since, is_carried, is_chosen)
VALUES (@device_id, 'unknown', @now, true, @is_chosen)
ON CONFLICT (device_id) DO UPDATE
SET is_carried = true,
    is_chosen = excluded.is_chosen;

-- name: ForgetPresence :exec
DELETE FROM device_presence
USING devices
WHERE devices.id = device_presence.device_id AND devices.removed_at IS NOT NULL;

-- name: ListHeldAlerts :many
SELECT * FROM device_held_alerts ORDER BY held_at, device_id;

-- name: HoldAlert :exec
INSERT INTO device_held_alerts (device_id, held_at, expected_on)
VALUES (@device_id, @held_at, @expected_on)
ON CONFLICT (device_id) DO UPDATE
SET held_at = excluded.held_at, expected_on = excluded.expected_on, place_out_at = NULL;

-- name: HoldAlertsOfPlace :exec
INSERT INTO device_held_alerts (device_id, held_at, expected_on, place_out_at)
SELECT device_id, @seen_at::timestamptz, device_id = ANY(@expected_on::text[]), @seen_at::timestamptz
FROM unnest(@device_ids::text[]) AS device_id
ON CONFLICT (device_id) DO UPDATE SET place_out_at = excluded.place_out_at;

-- name: ForgetHeldAlerts :exec
DELETE FROM device_held_alerts WHERE device_id = ANY(@device_ids::text[]);
