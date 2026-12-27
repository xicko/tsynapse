use std::sync::mpsc::{Receiver, channel};

use super::{
    testing::{Fake, owned},
    *,
};

const TEXT: &str = "public.utf8-plain-text";
const CONCEALED: &str = "org.nspasteboard.ConcealedType";

fn start() -> (Fake, Arc<Clipboard>, Receiver<Told>) {
    let fake = Fake::default();
    let (sender, told) = channel();
    let clipboard = Clipboard::new(fake.opener(), move |one| drop(sender.send(one)));
    assert_eq!(clipboard.start(), None);
    (fake, clipboard, told)
}

fn copied(told: &Receiver<Told>) -> Vec<String> {
    told.try_iter()
        .filter_map(|one| match one {
            Told::Copied(text) => Some(text),
            Told::Ignored | Told::Refusal(_) => None,
        })
        .collect()
}

fn clip(text: &str, seconds_old: u64, seconds_left: Option<u64>) -> Clip {
    Clip {
        text: text.into(),
        seconds_old,
        seconds_left,
    }
}

#[test]
fn what_is_copied_travels_in_its_order() {
    let (fake, _clipboard, told) = start();
    fake.copy(&[TEXT], "one");
    fake.copy(&[TEXT], "two");
    fake.copy(&[TEXT], " \n");
    fake.copy(&[TEXT], &"a".repeat(LONGEST_TEXT + 1));
    fake.copy(&[TEXT], &"a".repeat(LONGEST_TEXT));
    let texts = copied(&told);
    assert_eq!(texts[..2], ["one", "two"]);
    assert_eq!(texts.len(), 3);
}

#[test]
fn a_marked_text_is_never_read() {
    let (fake, _clipboard, told) = start();
    fake.copy(&[TEXT, CONCEALED], "a secret");
    assert_eq!(fake.reads(), 0);
    assert!(copied(&told).is_empty());
}

#[test]
fn a_secret_that_comes_while_another_text_is_read_stays_here() {
    let (fake, _clipboard, told) = start();
    let secret = (owned(&[TEXT, CONCEALED]), "a secret".into());
    fake.with(|content| content.changes_while_read = Some(secret));
    fake.copy(&[TEXT], "one");
    assert_eq!(fake.reads(), 1);
    assert!(copied(&told).is_empty());
}

#[test]
fn nothing_is_read_while_it_is_off() {
    let (fake, clipboard, told) = start();
    clipboard.stop();
    fake.copy(&[TEXT], "one");
    assert_eq!(fake.reads(), 0);
    clipboard.put(clip("two", 0, None));
    assert_eq!(fake.there(), "one");
    clipboard.start();
    fake.copy(&[TEXT], "three");
    assert_eq!(copied(&told), ["three"]);
}

#[test]
fn what_came_from_another_device_does_not_go_back() {
    let (fake, clipboard, told) = start();
    clipboard.put(clip("from the phone", 0, None));
    assert_eq!(fake.there(), "from the phone");
    fake.tell();
    assert_eq!(fake.reads(), 0);
    fake.copy(&[TEXT], "from the phone");
    assert!(copied(&told).is_empty(), "a clipboard manager made an echo");
    fake.copy(&[TEXT], "two");
    fake.copy(&[TEXT], "from the phone");
    assert_eq!(copied(&told), ["two", "from the phone"]);
}

#[test]
fn an_older_text_does_not_replace_what_was_copied_here() {
    let (fake, clipboard, _told) = start();
    clipboard.put(clip("before", 300, None));
    assert_eq!(fake.there(), "before");
    fake.copy(&[TEXT, CONCEALED], "a secret");
    clipboard.put(clip("old", 300, None));
    assert_eq!(fake.there(), "a secret");
    clipboard.put(clip("new", 0, None));
    assert_eq!(fake.there(), "new");
}

#[test]
fn a_secret_leaves_the_clipboard_after_its_time() {
    let (fake, clipboard, _told) = start();
    clipboard.put(clip("a secret", 0, Some(600)));
    clipboard.put(clip("another secret", 0, Some(600)));
    clipboard.clear(1);
    assert_eq!(fake.there(), "another secret");
    clipboard.clear(2);
    assert_eq!(fake.there(), "");
    clipboard.put(clip("a secret", 0, Some(600)));
    fake.copy(&[TEXT], "mine");
    clipboard.clear(3);
    assert_eq!(fake.there(), "mine");
}

#[test]
fn a_taken_text_is_known_until_something_else_is_there() {
    let (fake, clipboard, _told) = start();
    let first = clipboard.take("again".into(), None).unwrap();
    assert!(clipboard.still_has(first));
    clipboard.put(clip("from the phone", 0, None));
    assert!(!clipboard.still_has(first));
    let second = clipboard.take("again".into(), None).unwrap();
    fake.copy(&[TEXT], "again");
    assert!(!clipboard.still_has(second));
}

#[test]
fn an_app_that_ends_leaves_no_secret_and_takes_nothing_else() {
    let (fake, clipboard, _told) = start();
    clipboard.take("a secret".into(), Some(600)).unwrap();
    clipboard.leave_no_secret();
    assert_eq!(fake.there(), "");
    clipboard.put(clip("a secret", 0, Some(600)));
    fake.copy(&[TEXT], "mine");
    clipboard.leave_no_secret();
    assert_eq!(fake.there(), "mine");
    clipboard.put(clip("a secret", 0, Some(600)));
    clipboard.put(clip("from the phone", 0, None));
    clipboard.leave_no_secret();
    assert_eq!(fake.there(), "from the phone");
}

#[test]
fn a_secret_leaves_by_itself() {
    let (fake, clipboard, _told) = start();
    clipboard.put(clip("a secret", 0, Some(1)));
    assert_eq!(fake.there(), "a secret");
    let end = Instant::now() + Duration::from_secs(10);
    while !fake.there().is_empty() && Instant::now() < end {
        thread::sleep(Duration::from_millis(20));
    }
    assert_eq!(fake.there(), "");
}

#[test]
fn a_mac_that_refuses_is_not_read_until_it_allows_it() {
    let (fake, clipboard, told) = start();
    fake.with(|content| content.refusal = Some("no"));
    fake.copy(&[TEXT], "one");
    assert_eq!(fake.reads(), 0);
    assert!(matches!(told.try_recv(), Ok(Told::Refusal(Some("no")))));
    assert_eq!(clipboard.start(), Some("no"));
    fake.with(|content| content.refusal = None);
    fake.copy(&[TEXT], "two");
    assert!(matches!(told.try_recv(), Ok(Told::Refusal(None))));
    assert_eq!(copied(&told), ["two"]);
}

#[test]
fn only_the_next_copy_is_left_alone() {
    let (fake, clipboard, told) = start();
    clipboard.ignore_next(true);
    clipboard.put(clip("from the phone", 0, None));
    fake.tell();
    assert!(told.try_recv().is_err(), "our own text is not a copy");
    fake.copy(&[TEXT], "one");
    assert_eq!(fake.reads(), 0);
    assert!(matches!(told.try_recv(), Ok(Told::Ignored)));
    fake.copy(&[TEXT], "two");
    assert_eq!(copied(&told), ["two"]);
    clipboard.ignore_next(true);
    clipboard.ignore_next(false);
    fake.copy(&[TEXT], "three");
    assert_eq!(copied(&told), ["three"]);
}

#[test]
fn a_text_is_taken_also_while_it_is_off_and_does_not_go_out() {
    let (fake, clipboard, told) = start();
    clipboard.take("again".into(), None).unwrap();
    fake.tell();
    assert_eq!(fake.there(), "again");
    clipboard.put(clip("older", 300, None));
    assert_eq!(fake.there(), "again");
    assert!(copied(&told).is_empty());

    let fake = Fake::default();
    let closed = Clipboard::new(fake.opener(), |_| {});
    closed.take("a secret".into(), Some(600)).unwrap();
    assert_eq!(fake.there(), "a secret");
    closed.clear(1);
    assert_eq!(fake.there(), "");
}
