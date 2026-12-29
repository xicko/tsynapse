use std::{
    fs,
    io::{BufRead, BufReader, Write},
    net::{TcpListener, TcpStream},
    sync::{Arc, mpsc::channel},
    thread,
    time::Instant,
};

use tauri::async_runtime::block_on;

use super::*;
use crate::{node::sidecar, settings::Settings};

const PAGE: &str = "main";

fn launch(hub: &str) -> Launch {
    launch_into(hub, None)
}

fn launch_into(hub: &str, downloads: Option<&Path>) -> Launch {
    let settings = Settings {
        hub: Some(hub.into()),
        ..Settings::default()
    };
    let downloads = downloads.map(|folder| folder.to_string_lossy().into_owned());
    Launch::deliveries(&settings, downloads).unwrap()
}

fn wish(id: &str) -> Wish {
    Wish {
        id: id.into(),
        request: "upload-1".into(),
        name: "a \"b\"\n.jpg".into(),
        recipient_id: "n4".into(),
        keep_seconds: None,
        folder: Some("day".into()),
        group: Some(Group {
            key: "k".into(),
            name: "Trip".into(),
            count: 2,
        }),
    }
}

fn order(id: &str) -> Order {
    Order {
        id: id.into(),
        request: "download-1".into(),
        file_id: "01987654-3210-7000-8000-000000000001".into(),
        name: "a.txt".into(),
        size_bytes: 10,
        sha256: "84d89877f0d4041efb6bf91a16f0248f2fd573e6af05c19f96bedb9f882f7882".into(),
        folder: None,
        group: None,
    }
}

fn problem(outcome: Outcome) -> String {
    outcome.unwrap_err().to_string()
}

#[test]
fn a_file_is_handed_over_in_one_line() {
    let said = Said::Begin {
        path: Path::new("/work/a.jpg"),
        wish: &wish("one"),
    };
    let line = serde_json::to_string(&said).unwrap();
    let told: serde_json::Value = serde_json::from_str(&line).unwrap();
    assert!(!line.contains('\n'));
    assert_eq!(
        told,
        serde_json::json!({"begin": {
            "path": "/work/a.jpg", "id": "one", "request": "upload-1", "name": "a \"b\"\n.jpg", "recipientId": "n4",
            "keepSeconds": null, "folder": "day", "group": {"key": "k", "name": "Trip", "count": 2},
        }})
    );
    assert_eq!(
        serde_json::to_string(&Said::Stop("one")).unwrap(),
        r#"{"stop":"one"}"#
    );
}

#[test]
fn a_program_that_is_not_there_is_said_at_once() {
    let folder = tempfile::tempdir().unwrap();
    let deliveries = Deliveries::new(folder.path().join("tsyn"));
    for _ in 0..2 {
        let wish = wish("one");
        let launch = launch("http://hub.test");
        let outcome = deliveries.deliver(launch, PAGE, &wish, folder.path(), |_| {});
        assert!(!problem(block_on(outcome)).is_empty());
    }
}

#[test]
fn the_real_program_understands_the_app() {
    let closed = TcpListener::bind("127.0.0.1:0").unwrap();
    let hub = format!("http://{}", closed.local_addr().unwrap());
    drop(closed);
    let folder = tempfile::tempdir().unwrap();
    let path = folder.path().join("a.jpg");
    fs::write(&path, "picture").unwrap();
    let deliveries = Arc::new(Deliveries::new(sidecar()));
    let (read, reads) = channel();
    let carrier = Arc::clone(&deliveries);
    let launch = launch(&hub).at_home_in(folder.path());
    let sending = thread::spawn(move || {
        let tell = move |progress| drop(read.send(progress));
        block_on(carrier.deliver(launch, PAGE, &wish("one"), &path, tell))
    });
    let step = reads.recv_timeout(Duration::from_secs(20)).unwrap();
    assert_eq!((step.step.as_str(), step.done_bytes), ("reading", 7));
    deliveries.stop("one".into());
    assert!(problem(sending.join().unwrap()).ends_with("it was stopped"));
    block_on(deliveries.end());
}

#[test]
fn a_download_is_asked_for_and_forgotten_in_one_line() {
    let line = serde_json::to_value(Said::Fetch(&order("one"))).unwrap();
    assert_eq!(
        line,
        serde_json::json!({"fetch": {
            "id": "one", "request": "download-1", "fileId": "01987654-3210-7000-8000-000000000001",
            "name": "a.txt", "sizeBytes": 10, "folder": null, "group": null,
            "sha256": "84d89877f0d4041efb6bf91a16f0248f2fd573e6af05c19f96bedb9f882f7882",
        }})
    );
    let said = Said::Forget {
        id: "two",
        request: "download-1",
    };
    assert_eq!(
        serde_json::to_string(&said).unwrap(),
        r#"{"forget":{"id":"two","request":"download-1"}}"#
    );
}

fn answer_from(hub: &TcpListener, content: &[u8], start: usize, end: usize) -> (String, TcpStream) {
    let (mut caller, _) = hub.accept().unwrap();
    let mut asked = String::new();
    let mut lines = BufReader::new(caller.try_clone().unwrap());
    while !asked.ends_with("\r\n\r\n") {
        assert!(lines.read_line(&mut asked).unwrap() > 0);
    }
    let (last, size) = (content.len() - 1, content.len());
    let head = format!(
        "HTTP/1.1 206 Partial Content\r\nContent-Range: bytes {start}-{last}/{size}\r\n\
         Content-Length: {}\r\n\r\n",
        size - start
    );
    caller.write_all(head.as_bytes()).unwrap();
    caller.write_all(&content[start..end]).unwrap();
    (asked.to_lowercase(), caller)
}

#[test]
fn a_download_goes_on_at_its_byte_when_the_app_is_open_again() {
    let hub = TcpListener::bind("127.0.0.1:0").unwrap();
    let address = format!("http://{}", hub.local_addr().unwrap());
    let (home, downloads) = (tempfile::tempdir().unwrap(), tempfile::tempdir().unwrap());
    let fetch = |id: &'static str| {
        let deliveries = Arc::new(Deliveries::new(sidecar()));
        let launch = launch_into(&address, Some(downloads.path())).at_home_in(home.path());
        let carrier = Arc::clone(&deliveries);
        let fetching =
            thread::spawn(move || block_on(carrier.fetch(launch, PAGE, &order(id), |_| {})));
        (deliveries, fetching)
    };
    let left = || {
        let files = fs::read_dir(downloads.path()).unwrap();
        files.map(|file| file.unwrap().path()).collect::<Vec<_>>()
    };

    let (first, fetching) = fetch("one");
    let (asked, _caller) = answer_from(&hub, b"0123456789", 0, 6);
    assert!(asked.contains("range: bytes=0-\r\n"), "{asked}");
    let deadline = Instant::now() + Duration::from_secs(20);
    while !left()
        .iter()
        .any(|part| fs::read(part).unwrap() == b"012345")
    {
        assert!(Instant::now() < deadline, "the first bytes never came");
        thread::yield_now();
    }
    assert!(first.is_fetching());
    block_on(first.end());
    assert!(fetching.join().unwrap().is_err());

    let (second, fetching) = fetch("two");
    let (asked, _caller) = answer_from(&hub, b"0123456789", 6, 10);
    assert!(asked.contains("range: bytes=6-\r\n"), "{asked}");
    assert_eq!(fetching.join().unwrap().unwrap(), "fetched");
    assert!(!second.is_fetching());
    assert_eq!(left(), [downloads.path().join("a.txt")]);
    assert_eq!(fs::read(&left()[0]).unwrap(), b"0123456789");
    block_on(second.end());
}

#[cfg(unix)]
mod scripts {
    use tempfile::TempDir;

    use super::*;
    use crate::node::install_program;

    const SOON: Duration = Duration::from_secs(20);
    const ENDS_WITH_THE_INPUT: &str = "while read line; do :; done";

    fn program(body: &str) -> (Arc<Deliveries>, TempDir) {
        let folder = tempfile::tempdir().unwrap();
        let binary = folder.path().join("tsyn");
        let text =
            format!("#!/bin/sh\necho start >> \"$0.starts\"\n{body}\necho end >> \"$0.ends\"\n");
        install_program(&binary, &text);
        (Arc::new(Deliveries::new(binary)), folder)
    }

    fn lines(folder: &TempDir, name: &str) -> usize {
        fs::read_to_string(folder.path().join(name)).map_or(0, |text| text.lines().count())
    }

    fn until(what: &str, is_true: impl Fn() -> bool) {
        let deadline = Instant::now() + SOON;
        while !is_true() {
            assert!(Instant::now() < deadline, "waited in vain: {what}");
            thread::yield_now();
        }
    }

    fn send(deliveries: &Arc<Deliveries>, id: &'static str) -> thread::JoinHandle<Outcome> {
        send_from(PAGE, deliveries, id)
    }

    fn send_from(
        page: &'static str,
        deliveries: &Arc<Deliveries>,
        id: &'static str,
    ) -> thread::JoinHandle<Outcome> {
        let deliveries = Arc::clone(deliveries);
        thread::spawn(move || {
            let (launch, path) = (launch("http://hub.test"), Path::new("/work/a.jpg"));
            block_on(deliveries.deliver(launch, page, &wish(id), path, |_| {}))
        })
    }

    #[test]
    fn the_page_hears_how_far_it_is_and_the_program_ends_after_the_last_file() {
        let (deliveries, folder) = program(
            r#"read line
echo 'no line of the program'
echo '{"id":"another","progress":{"step":"hub","doneBytes":1}}'
echo '{"id":"one","progress":{"step":"direct","doneBytes":3}}'
echo '{"id":"one","progress":{"step":"hub","doneBytes":4,"uploadId":"u1"}}'
echo '{"id":"one","ended":{"way":"hub"}}'
while read line; do :; done"#,
        );
        for round in 1..=2 {
            let (sender, steps) = channel();
            let tell = move |progress| sender.send(progress).unwrap();
            let (wish, path) = (wish("one"), Path::new("/work/a.jpg"));
            let sending = deliveries.deliver(launch("http://hub.test"), PAGE, &wish, path, tell);
            assert_eq!(block_on(sending).unwrap(), "hub");
            let steps: Vec<_> = steps.iter().collect();
            let step = |step: &str, done_bytes, upload_id: Option<&str>| Progress {
                step: step.into(),
                done_bytes,
                upload_id: upload_id.map(Into::into),
            };
            assert_eq!(steps, [step("direct", 3, None), step("hub", 4, Some("u1"))]);
            until("the program ends", || lines(&folder, "tsyn.ends") == round);
        }
    }

    #[test]
    fn one_program_carries_files_that_go_together_and_stops_only_the_named_one() {
        let (deliveries, folder) = program(
            r#"while read line; do
case "$line" in
*stop*one*) echo '{"id":"one","ended":{"problem":"it was stopped"}}'; echo '{"id":"two","ended":{"way":"direct"}}';;
*begin*) echo x >> "$0.begun";;
esac
done"#,
        );
        let (one, two) = (send(&deliveries, "one"), send(&deliveries, "two"));
        until("both begin", || lines(&folder, "tsyn.begun") == 2);
        assert_eq!(deliveries.under_way(), 2);
        deliveries.stop("one".into());
        assert!(problem(one.join().unwrap()).ends_with("it was stopped"));
        assert_eq!(two.join().unwrap().unwrap(), "direct");
        assert_eq!(deliveries.under_way(), 0);
        assert_eq!(lines(&folder, "tsyn.starts"), 1);
    }

    #[test]
    fn a_stop_that_comes_before_its_file_is_not_lost() {
        let (deliveries, folder) = program(ENDS_WITH_THE_INPUT);
        deliveries.stop("one".into());
        assert!(send(&deliveries, "one").join().unwrap().is_err());
        assert_eq!(lines(&folder, "tsyn.starts"), 0);
        let two = send(&deliveries, "two");
        until("it starts", || lines(&folder, "tsyn.starts") == 1);
        deliveries.stop("three".into());
        assert!(send(&deliveries, "three").join().unwrap().is_err());
        deliveries.stop_page(PAGE);
        assert!(two.join().unwrap().is_err());
    }

    #[test]
    fn a_page_that_is_gone_ends_what_it_sent() {
        let (deliveries, folder) = program(ENDS_WITH_THE_INPUT);
        let sending = send(&deliveries, "one");
        until("it starts", || lines(&folder, "tsyn.starts") == 1);
        deliveries.stop_page(PAGE);
        assert!(problem(sending.join().unwrap()).ends_with("it was interrupted"));
        until("the program ends", || lines(&folder, "tsyn.ends") == 1);
    }

    #[test]
    fn a_page_that_opens_or_goes_leaves_the_files_of_the_others() {
        let (deliveries, folder) = program(
            r#"while read line; do
case "$line" in
*stop*one*) echo '{"id":"two","ended":{"way":"direct"}}';;
*begin*) echo x >> "$0.begun";;
esac
done"#,
        );
        let (one, two) = (
            send_from("session-1", &deliveries, "one"),
            send(&deliveries, "two"),
        );
        until("both begin", || lines(&folder, "tsyn.begun") == 2);
        deliveries.stop_page("session-2");
        deliveries.stop_page("session-1");
        assert!(problem(one.join().unwrap()).ends_with("it was interrupted"));
        assert_eq!(two.join().unwrap().unwrap(), "direct");
        assert_eq!(lines(&folder, "tsyn.starts"), 1);
    }

    #[test]
    fn a_program_that_breaks_leaves_the_file_to_the_page() {
        let (deliveries, folder) = program("read line; echo 'tsyn: no luck' >&2; exit 1");
        for starts in 1..=2 {
            let outcome = send(&deliveries, "one").join().unwrap();
            assert!(problem(outcome).ends_with("it was interrupted"));
            assert_eq!(lines(&folder, "tsyn.starts"), starts);
        }
    }

    #[test]
    fn nothing_starts_between_the_end_and_a_new_beginning() {
        let (deliveries, folder) = program(ENDS_WITH_THE_INPUT);
        let sending = send(&deliveries, "one");
        until("it starts", || lines(&folder, "tsyn.starts") == 1);
        block_on(deliveries.end());
        assert_eq!(lines(&folder, "tsyn.ends"), 1);
        assert!(sending.join().unwrap().is_err());
        assert!(send(&deliveries, "two").join().unwrap().is_err());
        assert_eq!(lines(&folder, "tsyn.starts"), 1);
        deliveries.begin_again();
        let sending = send(&deliveries, "three");
        until("it starts again", || lines(&folder, "tsyn.starts") == 2);
        block_on(deliveries.end());
        assert!(sending.join().unwrap().is_err());
    }
}
