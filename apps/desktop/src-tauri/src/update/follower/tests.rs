use std::sync::{
    Arc, Mutex,
    atomic::{AtomicBool, AtomicUsize, Ordering::SeqCst},
    mpsc::{Receiver, RecvTimeoutError, Sender, channel},
};

use super::*;

mod away;

const SOON: Duration = Duration::from_secs(20);
const A_WHILE: Duration = Duration::from_millis(300);
const LATER: Duration = Duration::from_secs(3_600);
const QUICK: Pace = Pace {
    first_look: LATER,
    next_look: LATER,
    next_try: Duration::from_millis(20),
    between_looks: Duration::ZERO,
    after_a_miss: LATER,
    time_to_answer: Duration::ZERO,
};

#[derive(Default)]
struct Hub {
    is_away: AtomicBool,
    release: Mutex<Option<&'static str>>,
    refuses_the_file: AtomicBool,
    leaves_with_the_file: AtomicBool,
    refuses_the_install: AtomicBool,
    is_switched_off: AtomicBool,
    obstacle: Mutex<Option<&'static str>>,
    refuses_new_work: AtomicBool,
    keeps_the_work: AtomicBool,
    work_begins_later: AtomicBool,
    work_begins_with_the_file: AtomicBool,
    asked: AtomicUsize,
    downloads: AtomicUsize,
    window_is_closed: AtomicBool,
    questions: Mutex<Vec<String>>,
    put_off: Mutex<Option<String>>,
}

struct Shop {
    hub: Arc<Hub>,
    steps: Sender<Step>,
    installs: Sender<(String, bool)>,
}

impl Source for Shop {
    type Update = &'static str;

    async fn look(&self) -> Result<Option<Self::Update>> {
        if self.hub.is_away.load(SeqCst) {
            return Err(Error::HubSilent);
        }
        Ok(*self.hub.release.lock().unwrap())
    }

    fn name(update: &Self::Update) -> String {
        update.split(" at ").next().unwrap().into()
    }

    async fn download(&self, update: &Self::Update) -> Result<Vec<u8>> {
        self.hub.downloads.fetch_add(1, SeqCst);
        if self.hub.work_begins_with_the_file.swap(false, SeqCst) {
            *self.hub.obstacle.lock().unwrap() = Some("an agent works");
        }
        if self.hub.leaves_with_the_file.swap(false, SeqCst) {
            return Err(Error::HubSilent);
        }
        if self.hub.refuses_the_file.load(SeqCst) {
            return Err(Error::Untrusted);
        }
        Ok(update.as_bytes().to_vec())
    }

    fn installs_by_itself(&self) -> bool {
        !self.hub.is_switched_off.load(SeqCst)
    }

    async fn asks(&self, release: &str) -> bool {
        let asks = self.hub.window_is_closed.load(SeqCst);
        if asks {
            self.hub.questions.lock().unwrap().push(release.into());
        }
        asks
    }

    fn is_put_off(&self, release: &str) -> bool {
        self.hub.put_off.lock().unwrap().as_deref() == Some(release)
    }

    fn put_off(&self, release: &str) {
        *self.hub.put_off.lock().unwrap() = Some(release.into());
    }

    async fn obstacle(&self) -> Option<String> {
        self.hub.obstacle.lock().unwrap().map(Into::into)
    }

    async fn rest(&self) -> Option<String> {
        let obstacle = self.obstacle().await;
        if obstacle.is_none() {
            self.hub.refuses_new_work.store(true, SeqCst);
        }
        obstacle
    }

    async fn consent(&self) -> Consent {
        if self.hub.work_begins_later.swap(false, SeqCst) {
            *self.hub.obstacle.lock().unwrap() = Some("an agent works");
            return Consent::Unneeded;
        }
        if self.hub.obstacle.lock().unwrap().is_none() {
            return Consent::Unneeded;
        }
        self.hub.asked.fetch_add(1, SeqCst);
        if self.hub.keeps_the_work.load(SeqCst) {
            Consent::Refused
        } else {
            Consent::Given
        }
    }

    async fn install(&self, _: &Self::Update, content: Vec<u8>, is_pressed: bool) -> Result<()> {
        if self.hub.refuses_the_install.load(SeqCst) {
            return Err(Error::NoUpdates);
        }
        let content = String::from_utf8(content).unwrap();
        let _ = self.installs.send((content, is_pressed));
        Ok(())
    }

    fn tell(&self, step: Step) {
        let _ = self.steps.send(step);
    }
}

struct Bench {
    hub: Arc<Hub>,
    follower: Follower,
    steps: Receiver<Step>,
    installs: Receiver<(String, bool)>,
}

impl Bench {
    fn new(release: Option<&'static str>, came_back: Option<Failure>, pace: Pace) -> Self {
        let hub = Arc::new(Hub {
            release: Mutex::new(release),
            ..Hub::default()
        });
        let (sender, steps) = channel();
        let (installed, installs) = channel();
        let shop = Shop {
            hub: Arc::clone(&hub),
            steps: sender,
            installs: installed,
        };
        Self {
            hub,
            follower: Follower::new(shop, came_back, pace),
            steps,
            installs,
        }
    }

    fn next(&self) -> Step {
        self.steps.recv_timeout(SOON).unwrap()
    }

    fn until(&self, wanted: &Step) {
        while self.next() != *wanted {}
    }

    fn nothing_more(&self) {
        assert_eq!(
            self.steps.recv_timeout(A_WHILE),
            Err(RecvTimeoutError::Timeout)
        );
    }

    fn installs(&self) -> Vec<(String, bool)> {
        self.installs.try_iter().collect()
    }

    fn installed(&self) -> (String, bool) {
        self.installs.recv_timeout(SOON).unwrap()
    }
}

fn waits_for_an_answer(release: &str) -> Step {
    Step::Ready {
        release: release.into(),
        reason: Reason::AskedToUpdate.said(),
    }
}

fn put_off(release: &str) -> Step {
    Step::PutOff {
        release: release.into(),
    }
}

fn installing(release: &str) -> Step {
    Step::Installing {
        release: release.into(),
    }
}

fn failed(release: &str, reason: &Error) -> Step {
    Step::Failed {
        release: release.into(),
        reason: reason.to_string(),
    }
}

#[test]
fn a_file_comes_from_the_address_that_answered_last() {
    let bench = Bench::new(Some("two at the usual address"), None, QUICK);
    bench.hub.is_switched_off.store(true, SeqCst);
    bench.follower.look();
    bench.until(&Step::OnHub {
        release: "two".into(),
    });
    *bench.hub.release.lock().unwrap() = Some("two at the other address");
    bench.follower.install();
    bench.until(&installing("two"));
    bench.nothing_more();
    assert_eq!(
        bench.installs(),
        [("two at the other address".into(), true)]
    );
}

#[test]
fn a_new_version_is_installed_once_nothing_is_in_the_way() {
    let bench = Bench::new(Some("two"), None, QUICK);
    *bench.hub.obstacle.lock().unwrap() = Some("the window is open");
    bench.follower.look();
    let waits = Step::Ready {
        release: "two".into(),
        reason: "the window is open".into(),
    };
    for _ in 0..3 {
        assert_eq!(bench.next(), waits);
    }
    assert!(bench.installs().is_empty());
    assert_eq!(bench.hub.downloads.load(SeqCst), 0);
    *bench.hub.obstacle.lock().unwrap() = None;
    bench.until(&installing("two"));
    bench.nothing_more();
    assert_eq!(bench.installs(), [("two".to_owned(), false)]);
    assert_eq!(bench.hub.downloads.load(SeqCst), 1);
}

#[test]
fn of_many_versions_a_busy_computer_loads_only_the_last() {
    let bench = Bench::new(None, None, QUICK);
    *bench.hub.obstacle.lock().unwrap() = Some("an agent works");
    for release in ["two", "three", "four"] {
        *bench.hub.release.lock().unwrap() = Some(release);
        bench.follower.look();
        bench.until(&Step::Ready {
            release: release.into(),
            reason: "an agent works".into(),
        });
    }
    *bench.hub.obstacle.lock().unwrap() = None;
    bench.until(&installing("four"));
    assert_eq!(bench.installed(), ("four".to_owned(), false));
    assert_eq!(bench.hub.downloads.load(SeqCst), 1);
}

#[test]
fn work_that_begins_with_the_download_goes_on() {
    let bench = Bench::new(Some("two"), None, QUICK);
    bench.hub.work_begins_with_the_file.store(true, SeqCst);
    bench.follower.look();
    for _ in 0..3 {
        let waits = Step::Ready {
            release: "two".into(),
            reason: "an agent works".into(),
        };
        assert_eq!(bench.next(), waits);
    }
    assert!(bench.installs().is_empty());
    assert!(!bench.hub.refuses_new_work.load(SeqCst));
    assert_eq!(bench.hub.downloads.load(SeqCst), 1);
    *bench.hub.obstacle.lock().unwrap() = None;
    bench.until(&installing("two"));
    assert_eq!(bench.installed(), ("two".to_owned(), false));
    assert!(bench.hub.refuses_new_work.load(SeqCst));
}

#[test]
fn a_press_asks_once_and_does_not_wait() {
    let bench = Bench::new(Some("two"), None, QUICK);
    *bench.hub.obstacle.lock().unwrap() = Some("an agent works");
    bench.follower.install();
    assert_eq!(bench.next(), installing("two"));
    bench.nothing_more();
    assert_eq!(bench.installs(), [("two".to_owned(), true)]);
    assert_eq!(bench.hub.asked.load(SeqCst), 1);
}

#[test]
fn a_press_with_nothing_at_work_asks_nothing() {
    let bench = Bench::new(Some("two"), None, QUICK);
    bench.follower.install();
    assert_eq!(bench.next(), installing("two"));
    assert_eq!(bench.hub.asked.load(SeqCst), 0);
}

#[test]
fn a_no_lets_the_work_go_on_and_the_update_comes_after_it() {
    let bench = Bench::new(Some("two"), None, QUICK);
    bench.hub.keeps_the_work.store(true, SeqCst);
    *bench.hub.obstacle.lock().unwrap() = Some("an agent works");
    bench.follower.install();
    let waits = Step::Ready {
        release: "two".into(),
        reason: Reason::WorkRuns.said(),
    };
    assert_eq!(bench.next(), waits);
    std::thread::sleep(A_WHILE);
    assert!(bench.installs().is_empty());
    *bench.hub.obstacle.lock().unwrap() = None;
    bench.until(&installing("two"));
    assert_eq!(bench.installed(), ("two".to_owned(), false));
    assert_eq!(bench.hub.asked.load(SeqCst), 1);
}

#[test]
fn a_no_with_the_switch_off_leaves_the_update_on_the_hub() {
    let bench = Bench::new(Some("two"), None, QUICK);
    bench.hub.is_switched_off.store(true, SeqCst);
    bench.hub.keeps_the_work.store(true, SeqCst);
    *bench.hub.obstacle.lock().unwrap() = Some("an agent works");
    bench.follower.install();
    let there = Step::OnHub {
        release: "two".into(),
    };
    assert_eq!(bench.next(), there);
    bench.nothing_more();
    assert!(bench.installs().is_empty());
    assert_eq!(bench.hub.downloads.load(SeqCst), 0);
}

#[test]
fn work_that_began_during_the_download_is_asked_about_too() {
    let bench = Bench::new(Some("two"), None, QUICK);
    bench.hub.work_begins_later.store(true, SeqCst);
    bench.hub.keeps_the_work.store(true, SeqCst);
    bench.hub.is_switched_off.store(true, SeqCst);
    bench.follower.install();
    let there = Step::OnHub {
        release: "two".into(),
    };
    assert_eq!(bench.next(), there);
    assert!(bench.installs().is_empty());
    assert_eq!(bench.hub.asked.load(SeqCst), 1);
    assert_eq!(bench.hub.downloads.load(SeqCst), 1);
}

#[test]
fn a_closed_window_asks_once_and_installs_after_some_time_without_an_answer() {
    let pace = Pace {
        time_to_answer: Duration::from_millis(200),
        ..QUICK
    };
    let bench = Bench::new(Some("two"), None, pace);
    bench.hub.window_is_closed.store(true, SeqCst);
    bench.follower.look();
    for _ in 0..3 {
        assert_eq!(bench.next(), waits_for_an_answer("two"));
    }
    assert!(bench.installs().is_empty());
    bench.until(&installing("two"));
    bench.nothing_more();
    assert_eq!(*bench.hub.questions.lock().unwrap(), ["two"]);
    assert_eq!(bench.installs(), [("two".to_owned(), false)]);
}

#[test]
fn later_holds_for_this_version_until_it_is_over_or_a_press() {
    let pace = Pace {
        time_to_answer: LATER,
        ..QUICK
    };
    let bench = Bench::new(Some("two"), None, pace);
    bench.hub.window_is_closed.store(true, SeqCst);
    bench.follower.later();
    bench.follower.look();
    assert_eq!(bench.next(), waits_for_an_answer("two"));
    bench.follower.later();
    bench.until(&put_off("two"));
    bench.nothing_more();
    bench.follower.look();
    assert_eq!(bench.next(), put_off("two"));
    *bench.hub.put_off.lock().unwrap() = None;
    bench.follower.look();
    assert_eq!(bench.next(), waits_for_an_answer("two"));
    assert_eq!(bench.hub.questions.lock().unwrap().len(), 2);
    bench.follower.later();
    bench.until(&put_off("two"));
    bench.follower.install();
    assert_eq!(bench.next(), installing("two"));
    bench.nothing_more();
    assert_eq!(bench.installs(), [("two".to_owned(), true)]);
}

#[test]
fn with_the_switch_off_it_only_asks() {
    let bench = Bench::new(Some("two"), None, QUICK);
    bench.hub.is_switched_off.store(true, SeqCst);
    bench.hub.window_is_closed.store(true, SeqCst);
    for _ in 0..2 {
        bench.follower.look();
        let there = Step::OnHub {
            release: "two".into(),
        };
        assert_eq!(bench.next(), there);
    }
    bench.nothing_more();
    assert_eq!(*bench.hub.questions.lock().unwrap(), ["two"]);
    assert!(bench.installs().is_empty());
}

#[test]
fn nothing_is_downloaded_with_the_switch_off() {
    let bench = Bench::new(Some("two"), None, QUICK);
    bench.hub.is_switched_off.store(true, SeqCst);
    bench.follower.look();
    let there = Step::OnHub {
        release: "two".into(),
    };
    assert_eq!(bench.next(), there);
    assert_eq!(bench.hub.downloads.load(SeqCst), 0);
    bench.follower.install();
    bench.until(&installing("two"));
}

#[test]
fn a_hub_with_nothing_newer_or_without_an_answer_changes_nothing() {
    let bench = Bench::new(None, None, QUICK);
    bench.follower.look();
    assert_eq!(bench.next(), Step::NothingNewer);
    bench.hub.is_away.store(true, SeqCst);
    bench.follower.install();
    let away = Step::HubAway {
        reason: Error::HubSilent.to_string(),
    };
    assert_eq!(bench.next(), away);
    bench.nothing_more();
    assert!(bench.installs().is_empty());
}

#[test]
fn a_file_with_a_wrong_signature_is_not_fetched_again_before_a_press_or_another_release() {
    let bench = Bench::new(Some("two"), None, QUICK);
    bench.hub.refuses_the_file.store(true, SeqCst);
    for _ in 0..3 {
        bench.follower.look();
        assert_eq!(bench.next(), failed("two", &Error::Untrusted));
    }
    assert_eq!(bench.hub.downloads.load(SeqCst), 1);
    assert!(!bench.hub.refuses_new_work.load(SeqCst));
    bench.follower.install();
    assert_eq!(bench.next(), failed("two", &Error::Untrusted));
    assert_eq!(bench.hub.downloads.load(SeqCst), 2);
    bench.hub.refuses_the_file.store(false, SeqCst);
    *bench.hub.release.lock().unwrap() = Some("three");
    bench.follower.look();
    assert_eq!(bench.next(), installing("three"));
}

#[test]
fn an_install_that_fails_is_told() {
    let bench = Bench::new(Some("two"), None, QUICK);
    bench.hub.refuses_the_install.store(true, SeqCst);
    bench.follower.look();
    assert_eq!(bench.next(), installing("two"));
    assert_eq!(bench.next(), failed("two", &Error::NoUpdates));
    bench.nothing_more();
}

#[test]
fn a_version_that_did_not_start_is_only_tried_again_by_a_press() {
    let came_back = Failure {
        release: "two".into(),
        reason: "it did not start".into(),
    };
    let told = Step::Failed {
        release: "two".into(),
        reason: "it did not start".into(),
    };
    let bench = Bench::new(Some("two"), Some(came_back), QUICK);
    assert_eq!(bench.next(), told);
    bench.follower.look();
    assert_eq!(bench.next(), told);
    assert_eq!(bench.hub.downloads.load(SeqCst), 0);
    bench.follower.install();
    assert_eq!(bench.next(), installing("two"));
}

#[test]
fn many_links_in_a_row_ask_once() {
    let pace = Pace {
        between_looks: LATER,
        ..QUICK
    };
    let bench = Bench::new(None, None, pace);
    for _ in 0..5 {
        bench.follower.linked();
    }
    assert_eq!(bench.next(), Step::NothingNewer);
    bench.nothing_more();
    bench.follower.look();
    assert_eq!(bench.next(), Step::NothingNewer);
}

#[test]
fn a_link_soon_after_a_look_is_made_up_for() {
    let pace = Pace {
        between_looks: Duration::from_millis(200),
        ..QUICK
    };
    let bench = Bench::new(None, None, pace);
    bench.follower.linked();
    assert_eq!(bench.next(), Step::NothingNewer);
    *bench.hub.release.lock().unwrap() = Some("two");
    bench.follower.linked();
    bench.until(&installing("two"));
}

#[test]
fn the_hub_is_asked_without_any_link() {
    let pace = Pace {
        first_look: Duration::from_millis(20),
        next_look: Duration::from_millis(20),
        ..QUICK
    };
    let bench = Bench::new(None, None, pace);
    for _ in 0..3 {
        assert_eq!(bench.next(), Step::NothingNewer);
    }
}
