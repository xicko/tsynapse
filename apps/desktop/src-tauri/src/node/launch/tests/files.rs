use super::*;

#[test]
fn folders_are_only_synced_when_that_is_on_and_agreed_to() {
    let capabilities = |settings: Settings| {
        let environment = Launch::node(&settings).unwrap().environment([], None);
        value(&environment, "TSYN_NODE_CAPABILITIES").unwrap()
    };
    let on = Settings {
        allowed: Allowed {
            folders: true,
            ..Allowed::default()
        },
        ..settings()
    };
    assert_eq!(capabilities(settings()), "battery");
    assert_eq!(capabilities(on.clone()), "battery,folders");
    assert_eq!(
        capabilities(Settings {
            hub_device: None,
            ..on
        }),
        "battery",
        "nobody knows which hub was agreed to"
    );
}

#[test]
fn files_are_only_shown_when_that_is_on_and_agreed_to() {
    let capabilities = |settings: Settings| {
        let environment = Launch::node(&settings).unwrap().environment([], None);
        value(&environment, "TSYN_NODE_CAPABILITIES").unwrap()
    };
    let on = Settings {
        allowed: Allowed {
            explorer: true,
            ..Allowed::default()
        },
        ..settings()
    };
    assert_eq!(capabilities(settings()), "battery");
    assert_eq!(capabilities(on.clone()), "battery,explorer");
    assert_eq!(
        capabilities(Settings {
            hub_device: None,
            ..on
        }),
        "battery",
        "nobody knows which hub was agreed to"
    );
}

#[test]
fn files_are_only_received_into_a_chosen_folder() {
    let folder = |settings: Settings| {
        let environment = Launch::node(&settings).unwrap().environment([], None);
        (
            value(&environment, "TSYN_NODE_CAPABILITIES").unwrap(),
            value(&environment, "TSYN_RECEIVE_DIR"),
        )
    };
    let on = Settings {
        allowed: Allowed {
            receive_folder: Some("/work/in, out".into()),
            ..Allowed::default()
        },
        ..settings()
    };
    assert_eq!(folder(settings()), ("battery".into(), None));
    assert_eq!(
        folder(on.clone()),
        ("battery,files".into(), Some("/work/in, out".into()))
    );
    assert_eq!(
        folder(Settings {
            hub_device: None,
            ..on
        }),
        ("battery".into(), None),
        "nobody knows which hub was agreed to"
    );
}
