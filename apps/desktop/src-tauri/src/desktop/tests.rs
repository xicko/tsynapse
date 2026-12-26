use std::{
    fs,
    path::Path,
    sync::mpsc::{Receiver, channel},
    time::Duration,
};

use serde_json::Value;
use tauri::{async_runtime::block_on, ipc::InvokeResponseBody};

use super::*;
use crate::{clipboard::testing::Fake, settings::PanelChoices};

const PAGE_STATE: &str = include_str!("../../../../mobile/src/testing/desktop-state.json");

fn start(folder: &Path) -> Arc<Desktop> {
    start_with(folder, |_| {}, |_| {})
}

fn start_with(
    folder: &Path,
    show_message: impl Fn(Message) + Send + Sync + 'static,
    show_requests: impl Fn(usize) + Send + Sync + 'static,
) -> Arc<Desktop> {
    let clipboard = Fake::default();
    start_beside(&clipboard, folder, show_message, show_requests)
}

fn start_beside(
    clipboard: &Fake,
    folder: &Path,
    show_message: impl Fn(Message) + Send + Sync + 'static,
    show_requests: impl Fn(usize) + Send + Sync + 'static,
) -> Arc<Desktop> {
    Desktop::start(Setup {
        show_message: Box::new(show_message),
        show_requests: Box::new(show_requests),
        ..setup(clipboard, folder)
    })
}

fn setup(clipboard: &Fake, folder: &Path) -> Setup {
    Setup {
        file: SettingsFile::new(&folder.join("config")),
        tsyn: folder.join("tsyn"),
        start_at_login: false,
        updates: false,
        system: "linux",
        screens: vec![System::MacOs],
        version: "1.2.3".into(),
        release: Some("2026-12-22-0123456789ab"),
        show_message: Box::new(|_| {}),
        withdraw_messages: Box::new(|_| {}),
        show_requests: Box::new(|_| {}),
        open_clipboard: clipboard.opener(),
        start_by_itself: Box::new(|| true),
        linked: Box::new(|| {}),
        keys_changed: Box::new(|| {}),
    }
}

fn watch(desktop: &Desktop) -> Receiver<Value> {
    watch_from(desktop, "main")
}

fn watch_from(desktop: &Desktop, page: &str) -> Receiver<Value> {
    let (sender, views) = channel();
    desktop.watch(
        page,
        Channel::new(move |body| {
            if let InvokeResponseBody::Json(text) = body {
                let _ = sender.send(serde_json::from_str(&text)?);
            }
            Ok(())
        }),
    );
    views
}

fn until(views: &Receiver<Value>, wanted: impl Fn(&Value) -> bool) -> Value {
    loop {
        let view = views.recv_timeout(Duration::from_secs(10)).unwrap();
        if wanted(&view) {
            return view;
        }
    }
}

#[test]
fn the_page_gets_the_state_at_once_and_then_every_change() {
    let folder = tempfile::tempdir().unwrap();
    let desktop = start(folder.path());
    let views = watch(&desktop);
    let mut known_to_the_page: Value = serde_json::from_str(PAGE_STATE).unwrap();
    known_to_the_page["panel"]["shortcut"] = PanelChoices::default().shortcut.into();
    assert_eq!(views.recv().unwrap(), known_to_the_page);
    desktop
        .change(|settings| {
            settings.use_hub(Some("http://hub.test".into()));
            Ok(())
        })
        .unwrap();
    let stopped = until(&views, |view| {
        view["nodeReport"]["status"]["state"] == "stopped"
    });
    assert_eq!(stopped["hub"], "http://hub.test");
    assert_eq!(stopped["nodeReport"]["status"]["retrySeconds"], 1);
    desktop.set_start_at_login(true);
    until(&views, |view| view["startAtLogin"] == true);
    block_on(desktop.end_programs());
}

#[test]
fn a_page_that_loads_again_replaces_the_old_one() {
    let folder = tempfile::tempdir().unwrap();
    let desktop = start(folder.path());
    let old = watch(&desktop);
    let new = watch(&desktop);
    desktop.set_start_at_login(true);
    until(&new, |view| view["startAtLogin"] == true);
    assert!(old.iter().all(|view| view["startAtLogin"] == false));
}

#[test]
fn each_window_hears_of_changes_until_its_page_is_gone() {
    let folder = tempfile::tempdir().unwrap();
    let desktop = start(folder.path());
    let (page, panel) = (watch(&desktop), watch_from(&desktop, "panel"));
    desktop.ignore_next_copy(true);
    until(&page, |view| view["ignoresNextCopy"] == true);
    until(&panel, |view| view["ignoresNextCopy"] == true);
    desktop.forget_page("panel");
    desktop.set_start_at_login(true);
    until(&page, |view| view["startAtLogin"] == true);
    assert!(panel.iter().all(|view| view["startAtLogin"] == false));
}

#[test]
fn each_opening_of_the_panel_is_told_with_its_part() {
    let folder = tempfile::tempdir().unwrap();
    let desktop = start(folder.path());
    let views = watch_from(&desktop, "panel");
    assert_eq!(desktop.part_of_the_panel(), Part::Now);
    for (times, part, name) in [(1, Part::Now, "now"), (2, Part::Copied, "copied")] {
        desktop.open_the_panel_at(part);
        let opened = until(&views, |view| view["panelOpening"]["times"] == times);
        assert_eq!(opened["panelOpening"]["part"], name);
        assert_eq!(desktop.part_of_the_panel(), part);
    }
}

#[test]
fn the_keys_of_the_panel_are_taken_only_while_the_hub_shares() {
    let folder = tempfile::tempdir().unwrap();
    let (sender, changes) = channel();
    let desktop = Desktop::start(Setup {
        keys_changed: Box::new(move || {
            let _ = sender.send(());
        }),
        ..setup(&Fake::default(), folder.path())
    });
    let keys = || {
        assert!(changes.try_iter().next().is_some());
        desktop.keys_of_the_panel()
    };
    let choose = |edit: fn(&mut Settings)| {
        let change = |settings: &mut Settings| {
            edit(settings);
            Ok(())
        };
        desktop.change(change).unwrap();
    };
    let share = |sharing| {
        desktop.follow(Event::News(News::Sharing { sharing }), |_, _| {});
    };
    let usual = PanelChoices::default().shortcut;
    assert_eq!(desktop.keys_of_the_panel(), None, "there is no hub");
    choose(|settings| settings.use_hub(Some("http://hub.test".into())));
    assert_eq!(keys(), None, "nobody turned it on");
    share(true);
    assert_eq!(keys(), usual);
    choose(|settings| settings.clipboard = false);
    assert!(
        changes.try_iter().next().is_none(),
        "a pause leaves the keys"
    );
    choose(|settings| settings.panel.shortcut = Some("Ctrl+Alt+KeyV".into()));
    assert_eq!(keys().as_deref(), Some("Ctrl+Alt+KeyV"));
    share(false);
    assert_eq!(keys(), None);
    share(true);
    choose(|settings| settings.use_hub(Some("http://another.test".into())));
    assert_eq!(keys(), None, "the other hub has to say so first");
    block_on(desktop.end_programs());
}

#[test]
fn a_change_that_is_refused_or_cannot_be_saved_changes_nothing() {
    let folder = tempfile::tempdir().unwrap();
    let desktop = start(folder.path());
    let refused = desktop.change(|settings| {
        settings.terminal = true;
        Err(Error::NoAgentFolder)
    });
    assert!(refused.is_err());
    assert!(!desktop.settings().terminal);
    fs::write(folder.path().join("config"), "in the way").unwrap();
    let unsaved = desktop.change(|settings| {
        settings.terminal = true;
        Ok(())
    });
    assert!(matches!(unsaved, Err(Error::Settings(_))));
    assert!(!desktop.settings().terminal);
}

#[test]
fn a_hub_can_only_be_agreed_to_while_it_is_connected() {
    let folder = tempfile::tempdir().unwrap();
    let desktop = start(folder.path());
    block_on(desktop.end_programs());
    let status = |device: &str| Report {
        status: Status::Linked {
            device: device.into(),
            capabilities: Vec::new(),
        },
        missing: Vec::new(),
    };
    desktop.show(|view| view.node_report = status("nHUB1CNTRL"));
    assert!(matches!(desktop.linked_hub(), Err(Error::NotLinked)));
    desktop.show(|view| view.settings.hub = Some("http://hub.test".into()));
    let hub = LinkedHub {
        address: "http://hub.test".into(),
        device: "nHUB1CNTRL".into(),
    };
    assert_eq!(desktop.linked_hub().unwrap(), hub);
    for report in [status(""), Report::default()] {
        desktop.show(|view| view.node_report = report);
        assert!(matches!(desktop.linked_hub(), Err(Error::NotLinked)));
    }
}

#[test]
fn notifications_can_be_agreed_to_beside_an_installed_node() {
    let folder = tempfile::tempdir().unwrap();
    let desktop = start(folder.path());
    block_on(desktop.end_programs());
    let linked = |device: &str| Status::Linked {
        device: device.into(),
        capabilities: Vec::new(),
    };
    desktop.show(|view| {
        view.settings.hub = Some("http://hub.test".into());
        view.node_report.status = Status::Elsewhere {
            holder: "service".into(),
            hub: "http://hub.test".into(),
        };
        view.news_status = Status::Off;
    });
    assert!(matches!(
        desktop.hub_for_notifications(),
        Err(Error::NoNews)
    ));
    desktop.show(|view| view.news_status = linked("nHUB1CNTRL"));
    assert_eq!(
        desktop.hub_for_notifications().unwrap().device,
        "nHUB1CNTRL"
    );
    assert!(matches!(desktop.linked_hub(), Err(Error::NotLinked)));
    desktop.show(|view| view.node_report.status = Status::Starting);
    assert!(matches!(
        desktop.hub_for_notifications(),
        Err(Error::NotLinked)
    ));
}

#[test]
fn the_app_starts_at_login_once_it_is_connected() {
    let folder = tempfile::tempdir().unwrap();
    let desktop = start(folder.path());
    let views = watch(&desktop);
    let report = |status| {
        let missing = Vec::new();
        desktop.follow(Event::Report(Report { status, missing }), |view, report| {
            view.news_status = report.status;
        });
    };
    report(Status::Starting);
    assert_eq!(views.iter().nth(1).unwrap()["startAtLogin"], false);
    report(Status::Linked {
        device: "nHUB1CNTRL".into(),
        capabilities: Vec::new(),
    });
    until(&views, |view| view["startAtLogin"] == true);
}

#[test]
fn an_update_that_failed_brings_the_node_back() {
    let folder = tempfile::tempdir().unwrap();
    let desktop = start(folder.path());
    desktop
        .change(|settings| {
            settings.use_hub(Some("http://hub.test".into()));
            Ok(())
        })
        .unwrap();
    block_on(desktop.end_programs());
    let views = watch(&desktop);
    views.recv().unwrap();
    desktop.start_programs_again();
    until(&views, |view| {
        view["nodeReport"]["status"]["state"] == "starting"
    });
    block_on(desktop.end_programs());
}

#[test]
fn the_node_starts_again_with_the_app() {
    let folder = tempfile::tempdir().unwrap();
    let first = start(folder.path());
    first
        .change(|settings| {
            settings.use_hub(Some("http://hub.test".into()));
            Ok(())
        })
        .unwrap();
    block_on(first.end_programs());
    let second = start(folder.path());
    let views = watch(&second);
    until(&views, |view| {
        view["nodeReport"]["status"]["state"] == "stopped"
    });
    block_on(second.end_programs());
}

#[test]
fn only_a_folder_for_files_that_is_there_can_be_opened() {
    let folder = tempfile::tempdir().unwrap();
    let desktop = start(folder.path());
    let receive_into = |path: Option<&Path>| {
        let chosen = path.map(|path| path.to_string_lossy().into_owned());
        desktop
            .change(|settings| {
                settings.receive_folder = chosen;
                Ok(())
            })
            .unwrap();
        desktop.receive_folder().ok()
    };
    let file = folder.path().join("file");
    fs::write(&file, "").unwrap();
    assert_eq!(receive_into(None), None);
    assert_eq!(receive_into(Some(&folder.path().join("gone"))), None);
    assert_eq!(receive_into(Some(&file)), None);
    let there = folder.path().to_string_lossy().into_owned();
    assert_eq!(receive_into(Some(folder.path())), Some(there));
    block_on(desktop.end_programs());
}

#[test]
fn a_page_that_is_gone_gets_nothing_until_the_next_one_watches() {
    let folder = tempfile::tempdir().unwrap();
    let desktop = start(folder.path());
    let gone = watch(&desktop);
    desktop.forget_page("main");
    desktop.set_start_at_login(true);
    assert!(gone.iter().all(|view| view["startAtLogin"] == false));
    let next = watch(&desktop);
    assert_eq!(next.recv().unwrap()["startAtLogin"], true);
}

#[cfg(unix)]
mod with_programs {
    use std::{os::unix::fs::PermissionsExt, sync::mpsc::RecvTimeoutError, thread, time::Instant};

    use super::*;

    const TSYN: &str = r#"#!/bin/sh
echo "$1" >> "$0.starts"
echo '{"level":"INFO","msg":"linked to the hub","device":"nHUB1CNTRL"}' >&2
[ "$1" = news ] && echo '{"waiting":2}' && echo '{"title":"phone","body":"Buy milk"}'
cat
"#;

    fn install(folder: &Path) {
        install_with_messages_of(folder, "news");
    }

    fn install_with_messages_of(folder: &Path, command: &str) {
        let program = folder.join("tsyn");
        fs::write(&program, TSYN.replace("news", command)).unwrap();
        fs::set_permissions(program, fs::Permissions::from_mode(0o755)).unwrap();
    }

    fn starts(folder: &Path, program: &str) -> usize {
        fs::read_to_string(folder.join("tsyn.starts"))
            .unwrap_or_default()
            .lines()
            .filter(|line| *line == program)
            .count()
    }

    fn choose(desktop: &Desktop, edit: impl FnOnce(&mut Settings)) {
        desktop
            .change(|settings| {
                edit(settings);
                Ok(())
            })
            .unwrap();
    }

    #[test]
    fn what_the_node_tells_is_shown_like_the_news() {
        let folder = tempfile::tempdir().unwrap();
        install_with_messages_of(folder.path(), "node");
        let (sender, shown) = channel();
        let show = move |message: Message| drop(sender.send(message.title));
        let desktop = start_with(folder.path(), show, |_| {});
        choose(&desktop, |settings| {
            settings.use_hub(Some("http://hub.test".into()));
        });
        let soon = Duration::from_secs(10);
        assert_eq!(shown.recv_timeout(soon).as_deref(), Ok("phone"));
        block_on(desktop.end_programs());
    }

    #[test]
    fn messages_are_shown_without_a_page_and_only_while_they_are_wanted() {
        let folder = tempfile::tempdir().unwrap();
        install(folder.path());
        let (sender, shown) = channel();
        let show = move |message: Message| drop(sender.send(message.body));
        let desktop = start_with(folder.path(), show, |_| {});
        choose(&desktop, |settings| {
            settings.use_hub(Some("http://hub.test".into()));
        });
        let soon = Duration::from_secs(10);
        assert_eq!(shown.recv_timeout(soon).as_deref(), Ok("Buy milk"));

        let views = watch(&desktop);
        until(&views, |view| {
            view["newsStatus"]["state"] == "linked"
                && view["nodeReport"]["status"]["state"] == "linked"
        });
        choose(&desktop, |settings| {
            settings.notifications = false;
            settings.clipboard = false;
        });
        until(&views, |view| view["newsStatus"]["state"] == "off");
        choose(&desktop, |settings| settings.notifications = true);
        assert_eq!(shown.recv_timeout(soon).as_deref(), Ok("Buy milk"));
        choose(&desktop, |settings| settings.node = false);
        until(&views, |view| {
            view["nodeReport"]["status"]["state"] == "off"
                && view["newsStatus"]["state"] == "linked"
        });
        block_on(desktop.end_programs());
        assert_eq!(starts(folder.path(), "news"), 2);
        assert_eq!(starts(folder.path(), "node"), 1, "it lost its terminals");
    }

    const COPIED: &str = "public.utf8-plain-text";
    const SHARES: &str = r#"#!/bin/sh
echo '{"level":"INFO","msg":"linked to the hub","device":"nHUB1CNTRL"}' >&2
[ "$1" = news ] || exec cat
echo '{"sharing":true}'
echo '{"kept":{"id":"k1","kind":"password"}}'
while read -r line; do
  echo "$line" >> "$0.said"
  echo '{"letGo":"k1"}'
  echo '{"paste":{"text":"from the phone","secondsOld":0}}'
done
"#;

    #[test]
    fn a_computer_shares_its_clipboard_while_the_hub_and_its_owner_want_it() {
        let folder = tempfile::tempdir().unwrap();
        let program = folder.path().join("tsyn");
        fs::write(&program, SHARES).unwrap();
        fs::set_permissions(&program, fs::Permissions::from_mode(0o755)).unwrap();
        let (sender, shown) = channel();
        let show = move |message: Message| drop(sender.send(message.title));
        let clipboard = Fake::default();
        let desktop = start_beside(&clipboard, folder.path(), show, |_| {});
        let views = watch(&desktop);
        assert!(!clipboard.is_watched());
        choose(&desktop, |settings| {
            settings.use_hub(Some("http://hub.test".into()));
        });
        let view = until(&views, |view| view["kept"]["id"] == "k1");
        assert_eq!(view["kept"]["kind"], "password");
        let soon = Duration::from_secs(10);
        let note = "One clipboard for your devices";
        assert_eq!(shown.recv_timeout(soon).as_deref(), Ok(note));

        clipboard.copy(&[COPIED], "Buy \"milk\"");
        until(&views, |view| view["kept"].is_null());
        let end = Instant::now() + soon;
        while clipboard.there() != "from the phone" && Instant::now() < end {
            thread::sleep(Duration::from_millis(5));
        }
        assert_eq!(clipboard.there(), "from the phone");
        let said = fs::read_to_string(folder.path().join("tsyn.said")).unwrap();
        assert_eq!(said, "{\"copied\":\"Buy \\\"milk\\\"\"}\n");

        choose(&desktop, |settings| settings.clipboard = false);
        until(&views, |view| view["newsStatus"]["state"] == "linked");
        choose(&desktop, |settings| settings.notifications = false);
        until(&views, |view| view["newsStatus"]["state"] == "off");
        assert!(!clipboard.is_watched());
        let once = shown.recv_timeout(Duration::from_millis(100));
        assert!(once.is_err(), "the note came twice");
        block_on(desktop.end_programs());
    }

    #[test]
    fn requests_wait_only_as_long_as_the_hub_can_say_so() {
        let folder = tempfile::tempdir().unwrap();
        install(folder.path());
        let (sender, counts) = channel();
        let count = move |waiting| {
            let _ = sender.send(waiting);
        };
        let desktop = start_with(folder.path(), |_| {}, count);
        let until = |wanted: usize| {
            while counts.recv_timeout(Duration::from_secs(10)).unwrap() != wanted {}
        };
        choose(&desktop, |settings| {
            settings.use_hub(Some("http://hub.test".into()));
        });
        until(2);
        choose(&desktop, |settings| settings.notifications = false);
        until(0);
        block_on(desktop.end_programs());
        let after = counts.recv_timeout(Duration::from_millis(100));
        assert_ne!(after, Ok(2));
        assert!(matches!(after, Ok(0) | Err(RecvTimeoutError::Timeout)));
    }
}
