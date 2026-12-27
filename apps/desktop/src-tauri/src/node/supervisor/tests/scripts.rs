use std::{fs, sync::mpsc::RecvTimeoutError};

use tempfile::TempDir;

use super::*;
use crate::{node::install_program, testing::written_lines};

const LINKED: &str =
    r#"echo '{"level":"INFO","msg":"linked to the hub","capabilities":["wake"]}' >&2"#;

fn script(body: &str, pace: Pace) -> (Bench, TempDir) {
    let folder = tempfile::tempdir().unwrap();
    let binary = folder.path().join("tsyn");
    let starts = folder.path().join("starts");
    let text = format!(
        "#!/bin/sh\necho \"$TSYN_HUB_URL\" >> '{}'\n{body}\n",
        starts.display()
    );
    install_program(&binary, &text);
    (Bench::new(binary, pace), folder)
}

fn starts(folder: &TempDir) -> usize {
    fs::read_to_string(folder.path().join("starts"))
        .map(|text| text.lines().count())
        .unwrap_or_default()
}

fn linked(status: &Status) -> bool {
    matches!(status, Status::Linked { .. })
}

#[test]
fn a_node_that_stops_says_why_and_comes_back_after_a_wait() {
    let (bench, folder) = script("echo 'tsyn: no luck' >&2; exit 1", QUICK);
    bench.supervisor.want(launch("http://hub.test"));
    let begun = Instant::now();
    for _ in 0..4 {
        let report = bench.until(stopped);
        let Status::Stopped { reason, .. } = report.status else {
            unreachable!();
        };
        assert_eq!(reason, "tsyn: no luck");
    }
    assert!(begun.elapsed() >= Duration::from_millis(20 + 40 + 80));
    block_on(bench.supervisor.end());
    assert!(starts(&folder) >= 4);
}

#[test]
fn a_node_keeps_its_input_until_it_must_stop() {
    let (bench, folder) = script(&format!("{LINKED}\ncat\necho over >> \"$0.over\""), QUICK);
    let over = folder.path().join("tsyn.over");
    bench.supervisor.want(launch("http://hub.test"));
    bench.until(linked);
    std::thread::sleep(Duration::from_millis(200));
    assert!(!over.exists());
    bench.supervisor.want(None);
    bench.until(|status| *status == Status::Off);
    assert!(over.exists());
    assert_eq!(starts(&folder), 1);
}

#[test]
fn a_program_hears_every_line_in_turn_and_none_from_before_its_start() {
    let hears = format!("{LINKED}\nwhile read line; do echo \"$line\" >> \"$0.heard\"; done");
    let (bench, folder) = script(&hears, QUICK);
    assert_eq!(block_on(bench.supervisor.rest()), None);
    bench.supervisor.say("too early".into());
    assert_eq!(block_on(bench.supervisor.rest()), None);
    bench.supervisor.want(launch("http://hub.test"));
    bench.until(linked);
    for line in ["one", "two", "three"] {
        bench.supervisor.say(line.into());
    }
    let deadline = Instant::now() + SOON;
    let mut heard = String::new();
    while heard.lines().count() < 3 && Instant::now() < deadline {
        std::thread::sleep(Duration::from_millis(20));
        heard = fs::read_to_string(folder.path().join("tsyn.heard")).unwrap_or_default();
    }
    assert_eq!(heard, "one\ntwo\nthree\n");
    block_on(bench.supervisor.end());
}

#[test]
fn a_node_says_what_it_holds_and_stays_as_it_is() {
    let hears = "read wish\necho \"$wish\" >> \"$0.wishes\"";
    let could = |reason: &str| {
        format!(
            r#"echo '{{"level":"INFO","msg":"the app asked whether the node could rest","reason":"{reason}"}}' >&2"#
        )
    };
    let holds =
        r#"echo '{"level":"INFO","msg":"the node cannot rest","reason":"an agent works"}' >&2"#;
    let (bench, folder) = script(
        &[
            LINKED,
            hears,
            &could("a shell"),
            hears,
            &could(""),
            hears,
            holds,
            "cat",
        ]
        .join("\n"),
        QUICK,
    );
    bench.supervisor.want(launch("http://hub.test"));
    bench.until(linked);
    let could_rest = || block_on(bench.supervisor.could_rest());
    assert_eq!(could_rest().as_deref(), Some("a shell"));
    assert_eq!(could_rest(), None);
    let obstacle = block_on(bench.supervisor.rest());
    assert_eq!(obstacle.as_deref(), Some("an agent works"));
    let wishes = fs::read_to_string(folder.path().join("tsyn.wishes")).unwrap();
    let asked = [COULD_REST, COULD_REST, REST].map(|about| request(about, Language::English));
    assert_eq!(wishes.trim(), asked.join("\n"));
    assert_eq!(starts(&folder), 1);
    block_on(bench.supervisor.end());
}

#[test]
fn a_node_names_what_would_end_with_it() {
    let names = r#"echo '{"level":"INFO","msg":"the app asked what would end with the node","work":["an agent at work in app","2 more"]}' >&2"#;
    let (bench, folder) = script(
        &format!("{LINKED}\nread wish\necho \"$wish\" > \"$0.wish\"\n{names}\ncat"),
        QUICK,
    );
    bench.supervisor.want(launch("http://hub.test"));
    bench.until(linked);
    assert_eq!(
        block_on(bench.supervisor.ends()).unwrap(),
        ["an agent at work in app", "2 more"]
    );
    let wish = fs::read_to_string(folder.path().join("tsyn.wish")).unwrap();
    assert_eq!(wish.trim(), request(ENDS, Language::English));
    block_on(bench.supervisor.end());
}

#[test]
fn a_node_that_says_nothing_is_not_taken_for_resting() {
    let pace = Pace {
        answer: Duration::from_millis(200),
        ..QUICK
    };
    let (bench, _folder) = script(&format!("{LINKED}\ncat > /dev/null"), pace);
    bench.supervisor.want(launch("http://hub.test"));
    bench.until(linked);
    assert_eq!(
        block_on(bench.supervisor.rest()),
        Some(Reason::NodeSilent.said())
    );
    assert_eq!(
        block_on(bench.supervisor.could_rest()),
        Some(Reason::NodeSilent.said())
    );
    assert_eq!(block_on(bench.supervisor.ends()), None);
    block_on(bench.supervisor.end());
}

#[test]
fn a_node_that_rests_when_nobody_waits_for_it_any_more_is_started_again() {
    let pace = Pace {
        answer: Duration::from_millis(100),
        ..QUICK
    };
    let rests = r#"echo '{"level":"INFO","msg":"the node rests, so the app can change to a new version"}' >&2"#;
    let (bench, folder) = script(
        &format!("{LINKED}\nread wish\nsleep 0.4\n{rests}\ncat"),
        pace,
    );
    bench.supervisor.want(launch("http://hub.test"));
    bench.until(linked);
    assert_eq!(
        block_on(bench.supervisor.rest()),
        Some(Reason::NodeSilent.said())
    );
    bench.until(linked);
    assert_eq!(starts(&folder), 2);
    block_on(bench.supervisor.end());
}

#[test]
fn a_node_that_does_not_listen_is_ended() {
    let pace = Pace {
        patience: Duration::from_millis(100),
        ..QUICK
    };
    let (bench, _folder) = script(
        &format!("trap '' TERM INT\n{LINKED}\nwhile :; do sleep 1; done"),
        pace,
    );
    bench.supervisor.want(launch("http://hub.test"));
    bench.until(linked);
    let asked = Instant::now();
    block_on(bench.supervisor.end());
    assert!(asked.elapsed() < Duration::from_secs(5));
}

#[test]
fn another_hub_replaces_the_node() {
    let (bench, folder) = script(&format!("{LINKED}\ncat"), QUICK);
    bench.supervisor.want(launch("http://one.test"));
    bench.until(linked);
    bench.supervisor.want(launch("http://one.test"));
    bench.supervisor.want(launch("http://two.test"));
    bench.until(linked);
    let starts = fs::read_to_string(folder.path().join("starts")).unwrap();
    assert_eq!(starts, "http://one.test\nhttp://two.test\n");
    block_on(bench.supervisor.end());
}

#[test]
fn a_change_reaches_the_node_that_runs() {
    let body = format!(
        "[ \"$TSYN_NODE_STAY_AWAKE\" = false ] && {LINKED}\n{LINKED}\nread -r line\necho \"$line\" > \"$0.heard\"\nexit 1"
    );
    let (bench, folder) = script(&body, QUICK);
    let settings = Settings {
        hub: Some("http://hub.test".into()),
        ..Settings::default()
    };
    bench.supervisor.want(Launch::node(&settings));
    bench.until(linked);
    bench.supervisor.want(Launch::node(&Settings {
        stay_awake: false,
        ..settings
    }));
    bench.until(stopped);
    let heard = fs::read_to_string(folder.path().join("tsyn.heard")).unwrap();
    assert!(heard.contains(r#""stayAwake":false"#), "{heard}");
    assert_eq!(starts(&folder), 1);
    for _ in 0..2 {
        bench.until(linked);
    }
    assert_eq!(starts(&folder), 2, "it starts again with what it was told");
    block_on(bench.supervisor.end());
}

#[test]
fn a_new_hub_does_not_wait_for_the_next_try() {
    let slow = Pace {
        first_delay: Duration::from_secs(60),
        ..QUICK
    };
    let (bench, _folder) = script(
        &format!("[ \"$TSYN_HUB_URL\" = http://good.test ] || exit 1\n{LINKED}\ncat"),
        slow,
    );
    bench.supervisor.want(launch("http://bad.test"));
    bench.until(stopped);
    bench.supervisor.want(launch("http://good.test"));
    bench.until(linked);
    block_on(bench.supervisor.end());
}

#[test]
fn a_node_ends_with_its_supervisor() {
    let (bench, folder) = script(&format!("{LINKED}\ncat"), QUICK);
    bench.supervisor.want(launch("http://hub.test"));
    bench.until(linked);
    let Bench {
        supervisor,
        reports,
        ..
    } = bench;
    drop(supervisor);
    assert_eq!(
        reports.recv_timeout(SOON),
        Err(RecvTimeoutError::Disconnected)
    );
    assert_eq!(starts(&folder), 1);
}

#[test]
fn nothing_starts_after_the_end() {
    let (bench, folder) = script(&format!("{LINKED}\ncat"), QUICK);
    block_on(bench.supervisor.end());
    block_on(bench.supervisor.end());
    bench.supervisor.want(launch("http://hub.test"));
    std::thread::sleep(Duration::from_millis(200));
    let Bench {
        supervisor,
        reports,
        ..
    } = bench;
    drop(supervisor);
    assert!(reports.iter().all(|report| report.status == Status::Off));
    assert_eq!(starts(&folder), 0);
}

#[test]
fn a_node_that_was_ended_for_nothing_can_begin_again() {
    let (bench, folder) = script(&format!("{LINKED}\ncat"), QUICK);
    bench.supervisor.want(launch("http://hub.test"));
    bench.until(linked);
    block_on(bench.supervisor.end());
    block_on(bench.supervisor.begin_again());
    bench.supervisor.want(launch("http://hub.test"));
    bench.until(linked);
    assert_eq!(starts(&folder), 2);
    block_on(bench.supervisor.begin_again());
    std::thread::sleep(Duration::from_millis(200));
    assert_eq!(starts(&folder), 2, "it was running");
    block_on(bench.supervisor.end());
}

#[test]
fn whoever_ends_the_node_does_not_wait_for_the_one_that_begins_again() {
    let (bench, folder) = script(&format!("{LINKED}\ncat\nsleep 0.4"), QUICK);
    bench.supervisor.want(launch("http://hub.test"));
    bench.until(linked);
    let supervisor = &bench.supervisor;
    std::thread::scope(|scope| {
        let ending = scope.spawn(|| block_on(async { timeout(SOON, supervisor.end()).await }));
        std::thread::sleep(Duration::from_millis(100));
        block_on(supervisor.begin_again());
        supervisor.want(launch("http://hub.test"));
        assert!(ending.join().unwrap().is_ok(), "it waits for ever");
    });
    bench.until(linked);
    assert_eq!(starts(&folder), 2);
    block_on(bench.supervisor.end());
}

#[test]
fn a_crash_is_reported_with_its_reason() {
    let trace = "echo 'panic: the battery exploded' >&2; echo '' >&2; echo 'goroutine 1 [running]:' >&2; echo '/src/main.go:4 +0x2c' >&2; exit 2";
    let (bench, _folder) = script(trace, QUICK);
    bench.supervisor.want(launch("http://hub.test"));
    let Status::Stopped { reason, .. } = bench.until(stopped).status else {
        unreachable!();
    };
    assert_eq!(reason, "panic: the battery exploded");
    block_on(bench.supervisor.end());
}

#[test]
fn messages_come_out_and_never_reach_the_log() {
    written_lines();
    let body = r#"[ "$1" = news ] || exit 1
echo '{"title":"phone","body":"Buy oats"}'
echo 'the password is not a message'
echo '{"title":7,"body":"a secret"}'
echo '{"title":"phone","body":"Buy bread"}'
echo '{"level":"INFO","msg":"linked to the hub"}' >&2
cat"#;
    let (bench, _folder) = script(body, QUICK);
    bench.supervisor.want(Launch::news(&Settings {
        hub: Some("http://hub.test".into()),
        ..Settings::default()
    }));
    let bodies: Vec<_> = bench
        .messages
        .iter()
        .take(2)
        .map(|message| message.body)
        .collect();
    assert_eq!(bodies, ["Buy oats", "Buy bread"]);
    bench.until(linked);
    block_on(bench.supervisor.end());
    let log = written_lines();
    assert!(
        log.iter()
            .any(|line| line.contains("news sent something unreadable"))
    );
    for private in ["oats", "password", "secret"] {
        assert!(!log.iter().any(|line| line.contains(private)), "{private}");
    }
}

#[test]
fn the_node_is_asked_in_the_language_of_the_app() {
    assert_eq!(
        request(ENDS, Language::Mongolian),
        r#"{"ends":true,"language":"mn"}"#
    );
}
