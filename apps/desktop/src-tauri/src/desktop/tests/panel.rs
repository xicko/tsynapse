use super::*;

#[test]
fn each_opening_of_the_panel_is_told_with_its_part() {
    let folder = tempfile::tempdir().unwrap();
    let desktop = start(folder.path());
    let views = watch_from(&desktop, "panel");
    assert_eq!(desktop.part_of_the_panel(), Part::Now);
    let openings = [
        (1, Part::Now, "now", true),
        (2, Part::Copied, "copied", false),
    ];
    for (times, part, name, pastes) in openings {
        desktop.open_the_panel_at(part, pastes);
        let opened = until(&views, |view| view["panelOpening"]["times"] == times);
        assert_eq!(opened["panelOpening"]["part"], name);
        assert_eq!(opened["pastesNow"], pastes);
        assert_eq!(desktop.part_of_the_panel(), part);
    }
}

#[test]
fn the_keys_of_the_copied_texts_are_taken_only_while_the_hub_shares() {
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
        desktop.keys_of_the_panel().shortcut
    };
    let choose = |edit: fn(&mut Settings)| {
        let change = |settings: &mut Settings| {
            edit(settings);
            Ok(())
        };
        desktop.change(change).unwrap();
    };
    let share = |sharing| {
        desktop.follow(
            Event::News(News::Sharing {
                sharing,
                pictures: false,
            }),
            |_, _| {},
        );
    };
    let usual = PanelChoices::default().shortcut;
    choose(|settings| settings.panel.now_shortcut = Some("Ctrl+Alt+KeyN".into()));
    assert_eq!(keys(), None, "there is no hub");
    assert_eq!(desktop.keys_of_the_panel().now_shortcut, None);
    choose(|settings| {
        settings.use_hub(Some("http://hub.test".into()));
    });
    assert_eq!(keys(), None, "nobody turned it on");
    let of_now = desktop.keys_of_the_panel().now_shortcut;
    assert_eq!(of_now.as_deref(), Some("Ctrl+Alt+KeyN"));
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
    choose(|settings| {
        settings.use_hub(Some("http://another.test".into()));
    });
    assert_eq!(keys(), None, "the other hub has to say so first");
    block_on(desktop.end_programs());
}
