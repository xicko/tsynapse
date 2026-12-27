use super::*;

fn waits(release: &str) -> Step {
    Step::Ready {
        release: release.into(),
        reason: "an agent works".into(),
    }
}

fn away() -> Step {
    Step::HubAway {
        reason: Error::HubSilent.to_string(),
    }
}

fn that_waits_with(release: &'static str) -> Bench {
    let bench = Bench::new(Some(release), None, QUICK);
    *bench.hub.obstacle.lock().unwrap() = Some("an agent works");
    bench.follower.look();
    bench.until(&waits(release));
    bench
}

#[test]
fn after_a_wait_only_the_version_that_the_hub_has_then_is_loaded() {
    let bench = that_waits_with("two");
    *bench.hub.release.lock().unwrap() = Some("three");
    *bench.hub.obstacle.lock().unwrap() = None;
    bench.until(&installing("three"));
    assert_eq!(bench.installed(), ("three".to_owned(), false));
    assert_eq!(bench.hub.downloads.load(SeqCst), 1);
}

#[test]
fn a_press_during_a_wait_loads_the_version_that_the_hub_has_now() {
    let bench = that_waits_with("two");
    *bench.hub.release.lock().unwrap() = Some("three");
    bench.follower.install();
    bench.until(&installing("three"));
    assert_eq!(bench.installed(), ("three".to_owned(), true));
    assert_eq!(bench.hub.downloads.load(SeqCst), 1);
}

#[test]
fn a_hub_that_is_away_after_a_wait_is_asked_again_with_the_next_link() {
    let bench = that_waits_with("two");
    bench.hub.is_away.store(true, SeqCst);
    *bench.hub.obstacle.lock().unwrap() = None;
    bench.until(&away());
    bench.nothing_more();
    assert_eq!(bench.hub.downloads.load(SeqCst), 0);
    bench.hub.is_away.store(false, SeqCst);
    bench.follower.linked();
    bench.until(&installing("two"));
}

#[test]
fn a_press_while_the_hub_is_away_asks_nobody_to_end_their_work() {
    let bench = that_waits_with("two");
    bench.hub.is_away.store(true, SeqCst);
    bench.follower.install();
    bench.until(&away());
    assert_eq!(bench.hub.asked.load(SeqCst), 0);
    assert_eq!(bench.hub.downloads.load(SeqCst), 0);
}

#[test]
fn a_hub_that_leaves_during_the_download_does_not_spoil_the_version() {
    let bench = Bench::new(Some("two"), None, QUICK);
    bench.hub.leaves_with_the_file.store(true, SeqCst);
    bench.follower.look();
    assert_eq!(bench.next(), failed("two", &Error::HubSilent));
    bench.nothing_more();
    bench.follower.linked();
    assert_eq!(bench.next(), installing("two"));
}

#[test]
fn a_look_without_an_answer_is_made_up_for_without_a_link() {
    let pace = Pace {
        after_a_miss: Duration::from_millis(20),
        ..QUICK
    };
    let bench = Bench::new(Some("two"), None, pace);
    bench.hub.is_away.store(true, SeqCst);
    bench.follower.look();
    for _ in 0..2 {
        assert_eq!(bench.next(), away());
    }
    bench.hub.is_away.store(false, SeqCst);
    bench.until(&installing("two"));
}
