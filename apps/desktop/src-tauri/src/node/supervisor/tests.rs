use std::{
    path::Path,
    sync::mpsc::{Receiver, channel},
};

use tauri::async_runtime::block_on;

use super::*;
use crate::{
    node::Message,
    settings::{Allowed, Settings},
};

#[cfg(unix)]
mod scripts;

const SOON: Duration = Duration::from_secs(20);
const QUICK: Pace = Pace {
    first_delay: Duration::from_millis(20),
    longest_delay: Duration::from_millis(80),
    stable_after: Duration::from_secs(60),
    patience: Duration::from_secs(10),
    answer: SOON,
};

struct Bench {
    supervisor: Supervisor,
    reports: Receiver<Report>,
    messages: Receiver<Message>,
}

impl Bench {
    fn new(binary: PathBuf, pace: Pace) -> Self {
        let (report, reports) = channel();
        let (message, messages) = channel();
        let supervisor = Supervisor::with_pace(binary, pace, move |event| match event {
            Event::Report(new) => drop(report.send(new)),
            Event::News(News::Message(new)) => drop(message.send(new)),
            Event::News(_) => {}
        });
        Self {
            supervisor,
            reports,
            messages,
        }
    }

    fn until(&self, wanted: impl Fn(&Status) -> bool) -> Report {
        let deadline = Instant::now() + SOON;
        loop {
            let left = deadline.saturating_duration_since(Instant::now());
            let report = self.reports.recv_timeout(left).unwrap();
            if wanted(&report.status) {
                return report;
            }
        }
    }
}

fn launch(hub: &str) -> Option<Launch> {
    Launch::node(&Settings {
        hub: Some(hub.into()),
        ..Settings::default()
    })
}

fn sidecar() -> PathBuf {
    let extension = env::consts::EXE_SUFFIX;
    let name = format!("tsyn-{}{extension}", env!("TAURI_ENV_TARGET_TRIPLE"));
    Path::new(env!("CARGO_MANIFEST_DIR"))
        .join("binaries")
        .join(name)
}

fn stopped(status: &Status) -> bool {
    matches!(status, Status::Stopped { .. })
}

#[test]
fn the_real_programs_start_report_and_end() {
    let closed = std::net::TcpListener::bind("127.0.0.1:0").unwrap();
    let settings = Settings {
        hub: Some(format!("http://{}", closed.local_addr().unwrap())),
        ..Settings::default()
    };
    drop(closed);
    let folder = tempfile::tempdir().unwrap();
    for launch in [Launch::node(&settings), Launch::news(&settings)] {
        let bench = Bench::new(sidecar(), QUICK);
        bench
            .supervisor
            .want(launch.map(|launch| launch.at_home_in(folder.path())));
        let report = bench.until(|status| matches!(status, Status::Unlinked { .. }));
        let Status::Unlinked { reason } = report.status else {
            unreachable!();
        };
        assert!(reason.contains("reach the hub"), "{reason}");
        assert!(
            bench.messages.try_recv().is_err(),
            "a message without a hub"
        );
        let asked = Instant::now();
        block_on(bench.supervisor.end());
        assert!(asked.elapsed() < Duration::from_secs(5), "it was killed");
    }
}

#[test]
fn a_real_node_takes_a_change_while_it_runs() {
    let closed = std::net::TcpListener::bind("127.0.0.1:0").unwrap();
    let before = Settings {
        hub: Some(format!("http://{}", closed.local_addr().unwrap())),
        hub_device: Some("nHUB1CNTRL".into()),
        ..Settings::default()
    };
    drop(closed);
    let folder = tempfile::tempdir().unwrap();
    let away = folder.path().join("away").join("files");
    let after = Settings {
        allowed: Allowed {
            receive_folder: Some(away.to_string_lossy().into_owned()),
            ..Allowed::default()
        },
        ..before.clone()
    };
    let at_home =
        |settings: &Settings| Launch::node(settings).map(|launch| launch.at_home_in(folder.path()));
    let bench = Bench::new(sidecar(), QUICK);
    bench.supervisor.want(at_home(&before));
    bench.until(|status| matches!(status, Status::Unlinked { .. }));
    bench.supervisor.want(at_home(&after));
    let deadline = Instant::now() + SOON;
    loop {
        let left = deadline.saturating_duration_since(Instant::now());
        let report = bench.reports.recv_timeout(left).unwrap();
        assert_ne!(report.status, Status::Starting, "it was started again");
        if report.missing.iter().any(|one| one.capability == "files") {
            break;
        }
    }
    block_on(bench.supervisor.end());
}

#[test]
fn a_real_node_with_nothing_to_do_rests() {
    let closed = std::net::TcpListener::bind("127.0.0.1:0").unwrap();
    let settings = Settings {
        hub: Some(format!("http://{}", closed.local_addr().unwrap())),
        ..Settings::default()
    };
    drop(closed);
    let folder = tempfile::tempdir().unwrap();
    let bench = Bench::new(sidecar(), QUICK);
    assert_eq!(block_on(bench.supervisor.rest()), None, "nothing runs yet");
    assert_eq!(block_on(bench.supervisor.could_rest()), None);
    assert_eq!(block_on(bench.supervisor.ends()), Some(Vec::new()));
    let launch = Launch::node(&settings).map(|launch| launch.at_home_in(folder.path()));
    bench.supervisor.want(launch);
    bench.until(|status| matches!(status, Status::Unlinked { .. }));
    assert_eq!(block_on(bench.supervisor.ends()), Some(Vec::new()));
    assert_eq!(block_on(bench.supervisor.could_rest()), None);
    assert_eq!(block_on(bench.supervisor.rest()), None);
    block_on(bench.supervisor.end());
}

#[test]
fn each_quick_stop_doubles_the_delay_up_to_the_longest() {
    let mut backoff = Backoff::new(PACE);
    let delays: Vec<u64> = (0..8)
        .map(|_| backoff.after(Duration::from_secs(1)).as_secs())
        .collect();
    assert_eq!(delays, [1, 2, 4, 8, 16, 32, 60, 60]);
}

#[test]
fn a_long_run_starts_the_delay_over() {
    let mut backoff = Backoff::new(PACE);
    for _ in 0..5 {
        backoff.after(Duration::ZERO);
    }
    assert_eq!(backoff.after(PACE.stable_after), PACE.first_delay);
    assert_eq!(backoff.after(Duration::ZERO), PACE.first_delay * 2);
}

#[test]
fn a_node_that_is_not_there_is_tried_again() {
    let folder = tempfile::tempdir().unwrap();
    let bench = Bench::new(folder.path().join("tsyn"), QUICK);
    bench.supervisor.want(launch("http://hub.test"));
    bench.until(stopped);
    bench.until(|status| *status == Status::Starting);
    bench.until(stopped);
    block_on(bench.supervisor.end());
}
