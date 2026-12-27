use std::{thread, time::Instant};

use super::{with_programs::choose, *};
use crate::node::install_program;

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
    install_program(&program, SHARES);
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
fn a_computer_says_once_that_pictures_go_by_themselves() {
    let folder = tempfile::tempdir().unwrap();
    let with_pictures = SHARES.replace("true}", r#"true,"pictures":true}"#);
    install_program(&folder.path().join("tsyn"), &with_pictures);
    let (sender, shown) = channel();
    let show = move |message: Message| drop(sender.send(message.title));
    let clipboard = Fake::default();
    let desktop = start_beside(&clipboard, folder.path(), show, |_| {});
    let views = watch(&desktop);
    choose(&desktop, |settings| {
        settings.use_hub(Some("http://hub.test".into()));
    });
    let soon = Duration::from_secs(10);
    let words = words();
    for title in [words.shares_texts.title, words.shares_pictures.title] {
        assert_eq!(shown.recv_timeout(soon).as_deref(), Ok(title));
    }
    until(&views, |view| view["kept"]["id"] == "k1");
    choose(&desktop, |settings| settings.clipboard = false);
    until(&views, |view| view["kept"].is_null());
    choose(&desktop, |settings| settings.clipboard = true);
    until(&views, |view| view["kept"]["id"] == "k1");
    assert!(shown.try_recv().is_err(), "a note came twice");
    block_on(desktop.end_programs());
}
