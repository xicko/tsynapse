use std::{cell::RefCell, os::unix::fs::PermissionsExt, process::Command, thread};

use tempfile::TempDir;

use super::*;

const QUICK: Pace = Pace {
    start: Duration::from_millis(300),
    proof: Duration::from_secs(20),
    look: Duration::from_millis(10),
};

const GOES_BACK: [&str; 3] = ["open new", "end new", "open old"];

fn version_of(bundle: &Path) -> String {
    fs::read_to_string(bundle.join("Contents/version")).unwrap()
}

fn allow(path: &Path, mode: u32) {
    fs::set_permissions(path, fs::Permissions::from_mode(mode)).unwrap();
}

fn lock(bundle: &Path, flag: &str) {
    let done = Command::new("/usr/bin/chflags")
        .arg(flag)
        .arg(bundle)
        .status();
    assert!(done.unwrap().success());
}

struct Bench {
    folder: TempDir,
    bundle: PathBuf,
}

impl Bench {
    fn new() -> Self {
        let folder = tempfile::tempdir().unwrap();
        let bundle = folder.path().join("Applications/tsynapse.app");
        let bench = Self { folder, bundle };
        bench.put("old");
        bench
    }

    fn put(&self, version: &str) {
        fs::create_dir_all(self.bundle.join("Contents")).unwrap();
        fs::write(self.bundle.join("Contents/version"), version).unwrap();
    }

    fn installed(&self) -> String {
        version_of(&self.bundle)
    }

    fn kept(&self) -> PathBuf {
        self.app().folder().join("previous/tsynapse.app")
    }

    fn app(&self) -> Trial {
        Trial::new(self.folder.path())
    }

    fn update(&self) {
        self.app().begin(&self.bundle, "2.0.0", "two").unwrap();
        self.put("new");
    }

    fn accompany(&self, open: impl Fn(&Path) -> io::Result<()>) -> Vec<String> {
        let (steps, ended) = self.try_to_accompany(open);
        ended.unwrap();
        steps
    }

    fn try_to_accompany(
        &self,
        open: impl Fn(&Path) -> io::Result<()>,
    ) -> (Vec<String>, io::Result<()>) {
        let steps = RefCell::new(Vec::new());
        let step = |step: &str, bundle: &Path| {
            steps
                .borrow_mut()
                .push(format!("{step} {}", version_of(bundle)));
        };
        let trial = self.app();
        let ended = accompany(
            trial.folder(),
            io::empty(),
            |bundle| {
                step("open", bundle);
                open(bundle)
            },
            |bundle| step("end", bundle),
            QUICK,
        );
        (steps.into_inner(), ended)
    }

    fn nothing_is_left(&self) {
        let left = fs::read_dir(self.bundle.parent().unwrap()).unwrap().count();
        assert_eq!(left, 1);
        assert!(!self.app().folder().join("previous").exists());
        assert!(!self.app().folder().join("trial.json").exists());
    }

    fn came_back(&self, reason: Reason) {
        assert_eq!(self.installed(), "old");
        self.nothing_is_left();
        let told = Failure {
            release: "two".into(),
            reason: reason.to_string(),
        };
        assert_eq!(self.app().arrive("1.0.0"), Some(told));
    }
}

#[test]
fn a_new_version_that_reaches_the_hub_stays() {
    let bench = Bench::new();
    bench.update();
    let opened = bench.accompany(|_| {
        let app = bench.app();
        assert_eq!(app.arrive("2.0.0"), None);
        app.reached_the_hub();
        Ok(())
    });
    assert_eq!(opened, ["open new"]);
    assert_eq!(bench.installed(), "new");
    bench.nothing_is_left();
}

#[test]
fn a_new_version_that_never_starts_gives_way_to_the_old_one() {
    let bench = Bench::new();
    bench.update();
    assert_eq!(bench.accompany(|_| Ok(())), GOES_BACK);
    bench.came_back(Reason::DidNotStart);
}

#[test]
fn a_new_version_that_macos_does_not_open_gives_way_at_once() {
    let bench = Bench::new();
    bench.update();
    let opened = bench.accompany(|_| match bench.installed().as_str() {
        "new" => Err(io::Error::other("it needs a newer macOS")),
        _ => Ok(()),
    });
    assert_eq!(opened, GOES_BACK);
    bench.came_back(Reason::DidNotOpen);
}

#[test]
fn a_new_version_that_runs_stays_when_opening_it_never_ended() {
    let bench = Bench::new();
    bench.update();
    let opened = bench.accompany(|_| {
        let app = bench.app();
        app.arrive("2.0.0");
        app.reached_the_hub();
        Err(ErrorKind::TimedOut.into())
    });
    assert_eq!(opened, ["open new"]);
    assert_eq!(bench.installed(), "new");
}

#[test]
fn an_app_is_opened_also_when_the_old_one_cannot_come_back() {
    let bench = Bench::new();
    bench.update();
    fs::remove_dir_all(bench.app().folder().join("previous")).unwrap();
    let (steps, ended) = bench.try_to_accompany(|_| Ok(()));
    assert_eq!(steps, ["open new", "end new", "open new"]);
    assert!(ended.is_err());
}

#[test]
fn the_old_version_opens_where_it_is_kept_when_it_cannot_be_put_back() {
    let bench = Bench::new();
    bench.update();
    let applications = bench.bundle.parent().unwrap();
    allow(applications, 0o555);
    let (steps, ended) = bench.try_to_accompany(|_| Ok(()));
    allow(applications, 0o755);
    assert_eq!(steps, GOES_BACK);
    assert!(ended.is_err());
    assert_eq!(bench.installed(), "new");
    let told = bench.app().arrive("1.0.0").unwrap();
    assert_eq!(told.release, "two");
    assert_eq!(version_of(&bench.kept()), "old");
}

#[test]
fn the_old_version_survives_each_try_to_put_it_back() {
    for can_be_copied in [true, false] {
        let bench = Bench::new();
        bench.update();
        let kept = bench.kept();
        let part = kept.join("Contents/part");
        fs::write(&part, "").unwrap();
        allow(&part, if can_be_copied { 0o644 } else { 0 });
        lock(&bench.bundle, "uchg");
        for _ in 0..2 {
            assert!(put_back(&kept, &bench.bundle).is_err());
            assert_eq!(version_of(&kept), "old");
            assert_eq!(bench.installed(), "new");
        }
        lock(&bench.bundle, "nouchg");
        put_back(&kept, &bench.bundle).unwrap();
        assert_eq!(bench.installed(), "old");
    }
}

#[test]
fn a_new_version_that_crashes_before_it_reaches_the_hub_gives_way() {
    let bench = Bench::new();
    bench.update();
    let opened = bench.accompany(|_| {
        if bench.installed() == "new" {
            drop(bench.app().arrive("2.0.0"));
        }
        Ok(())
    });
    assert_eq!(opened, GOES_BACK);
    bench.came_back(Reason::Stopped);
}

#[test]
fn a_new_version_without_a_hub_runs_on_and_keeps_the_old_one() {
    let bench = Bench::new();
    bench.update();
    let app = bench.app();
    let trial = bench.app();
    thread::scope(|scope| {
        let watcher = scope.spawn(|| {
            let pace = Pace {
                proof: Duration::from_millis(200),
                ..QUICK
            };
            accompany(trial.folder(), io::empty(), |_| Ok(()), |_| (), pace).unwrap();
        });
        assert_eq!(app.arrive("2.0.0"), None);
        watcher.join().unwrap();
    });
    assert_eq!(bench.installed(), "new");
    assert!(app.folder().join("previous/tsynapse.app").exists());
    app.reached_the_hub();
    bench.nothing_is_left();
}

#[test]
fn a_new_version_that_is_quit_is_not_a_failure() {
    let bench = Bench::new();
    bench.update();
    let opened = bench.accompany(|_| {
        let app = bench.app();
        app.arrive("2.0.0");
        app.leave();
        Ok(())
    });
    assert_eq!(opened, ["open new"]);
    assert_eq!(bench.installed(), "new");
}

#[test]
fn an_update_that_did_not_happen_is_forgotten_at_the_next_start() {
    let bench = Bench::new();
    bench.app().begin(&bench.bundle, "2.0.0", "two").unwrap();
    assert_eq!(bench.app().arrive("1.0.0"), None);
    bench.nothing_is_left();
}

#[test]
fn a_copy_that_breaks_off_leaves_nothing_behind() {
    let bench = Bench::new();
    let locked = bench.bundle.join("Contents/unreadable");
    fs::write(&locked, "").unwrap();
    allow(&locked, 0o000);
    assert!(bench.app().begin(&bench.bundle, "2.0.0", "two").is_err());
    bench.nothing_is_left();
    assert_eq!(bench.installed(), "old");
}

#[test]
fn a_version_that_works_ends_the_story_of_the_one_that_did_not() {
    let bench = Bench::new();
    bench.update();
    bench.accompany(|_| Ok(()));
    bench.app().begin(&bench.bundle, "3.0.0", "three").unwrap();
    let app = bench.app();
    app.arrive("3.0.0");
    app.reached_the_hub();
    assert_eq!(bench.app().arrive("3.0.0"), None);
}
