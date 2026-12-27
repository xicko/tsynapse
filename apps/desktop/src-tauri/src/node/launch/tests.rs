use super::*;
use crate::settings::Allowed;

fn settings() -> Settings {
    Settings {
        hub: Some("http://hub.test:7420".into()),
        hub_device: Some("nHUB1CNTRL".into()),
        ..Settings::default()
    }
}

fn value(environment: &BTreeMap<OsString, OsString>, name: &str) -> Option<String> {
    environment
        .get(OsStr::new(name))
        .map(|value| value.to_string_lossy().into_owned())
}

#[test]
fn the_node_runs_only_with_a_hub_and_the_switch_on() {
    assert_eq!(Launch::node(&Settings::default()), None);
    assert_eq!(
        Launch::node(&Settings {
            node: false,
            ..settings()
        }),
        None
    );
    assert!(Launch::node(&settings()).is_some());
}

#[test]
fn news_come_without_the_node_and_need_only_the_hub() {
    let silent = Settings {
        notifications: false,
        clipboard: false,
        ..settings()
    };
    assert_eq!(Launch::news(&Settings::default()), None);
    assert_eq!(Launch::news(&silent), None);
    let everything_else_changed = Settings {
        node: false,
        agent_folders: vec!["/work/one".into()],
        tray: false,
        ..settings()
    };
    let launch = Launch::news(&settings()).unwrap();
    assert_eq!(launch.command(), "news");
    assert_eq!(Launch::news(&everything_else_changed), Some(launch.clone()));
    let names: Vec<_> = launch
        .environment(
            [("TSYN_HUB_DEVICE".into(), "nOTHER9CNTRL".into())],
            Some(Path::new("/apps/tsynapse")),
        )
        .into_keys()
        .filter(|name| belongs_to_tsyn(name))
        .collect();
    assert_eq!(
        names,
        [
            "TSYN_HUB_URL",
            "TSYN_LOG_LEVEL",
            "TSYN_NEWS_CLIPBOARD",
            "TSYN_NODE_STOP_WITH_INPUT"
        ]
    );
}

#[test]
fn the_clipboard_and_the_messages_do_not_need_each_other() {
    let parts = |notifications, clipboard| {
        let chosen = Settings {
            notifications,
            clipboard,
            ..settings()
        };
        let environment = Launch::news(&chosen).unwrap().environment([], None);
        ["TSYN_NEWS_SILENT", "TSYN_NEWS_CLIPBOARD"].map(|name| value(&environment, name).is_some())
    };
    assert_eq!(parts(true, true), [false, true]);
    assert_eq!(parts(true, false), [false, false]);
    assert_eq!(parts(false, true), [true, true]);
}

#[test]
fn the_news_leave_files_to_a_node_that_receives_them() {
    let receives = |settings: &Settings| {
        let environment = Launch::news(settings).unwrap().environment([], None);
        environment.contains_key(OsStr::new("TSYN_RECEIVE_DIR"))
    };
    let on = Settings {
        node: true,
        hub_device: Some("nHUB1CNTRL".into()),
        allowed: Allowed {
            receive_folder: Some("/work/received".into()),
            ..Allowed::default()
        },
        ..settings()
    };
    assert!(receives(&on));
    for off in [
        Settings {
            node: false,
            ..on.clone()
        },
        Settings {
            hub_device: None,
            ..on.clone()
        },
        Settings {
            allowed: Allowed::default(),
            ..on.clone()
        },
    ] {
        assert!(!receives(&off));
    }
}

#[test]
fn a_second_right_for_the_same_hub_does_not_start_the_news_again() {
    let one = Settings {
        allowed: Allowed {
            terminal: true,
            ..Allowed::default()
        },
        ..settings()
    };
    let two = Settings {
        allowed: Allowed {
            mirror: true,
            ..one.allowed.clone()
        },
        ..one.clone()
    };
    assert_eq!(Launch::news(&one), Launch::news(&two));
}

#[test]
fn a_shell_and_agents_are_only_asked_for_when_they_are_on() {
    let capabilities = |settings: Settings| {
        let environment = Launch::node(&settings).unwrap().environment([], None);
        (
            value(&environment, "TSYN_NODE_CAPABILITIES").unwrap(),
            value(&environment, "TSYN_AGENT_ROOTS"),
        )
    };
    assert_eq!(
        capabilities(settings()),
        ("battery".into(), None),
        "the defaults"
    );
    let folders = vec!["/work/one".to_owned(), "/work/two".to_owned()];
    assert_eq!(
        capabilities(Settings {
            agent_folders: folders.clone(),
            allowed: Allowed {
                terminal: true,
                ..Allowed::default()
            },
            ..settings()
        }),
        ("battery,terminal".into(), None)
    );
    assert_eq!(
        capabilities(Settings {
            allowed: Allowed {
                agent: true,
                ..Allowed::default()
            },
            agent_folders: folders,
            ..settings()
        }),
        ("battery,agent".into(), Some("/work/one,/work/two".into()))
    );
    assert_eq!(
        capabilities(Settings {
            allowed: Allowed {
                agent: true,
                ..Allowed::default()
            },
            ..settings()
        }),
        ("battery".into(), None),
        "an agent without a folder"
    );
    assert_eq!(
        capabilities(Settings {
            allowed: Allowed {
                agent: true,
                terminal: true,
                ..Allowed::default()
            },
            agent_folders: vec!["/work/one".into()],
            hub_device: None,
            ..settings()
        }),
        ("battery".into(), None),
        "nobody knows which hub was agreed to"
    );
}

#[test]
fn a_computer_is_only_turned_off_from_elsewhere_when_that_is_on() {
    let capabilities = |power| {
        let launch = Launch::node(&Settings {
            allowed: Allowed {
                power,
                ..Allowed::default()
            },
            ..settings()
        });
        value(
            &launch.unwrap().environment([], None),
            "TSYN_NODE_CAPABILITIES",
        )
    };
    assert_eq!(capabilities(false).as_deref(), Some("battery"));
    assert_eq!(capabilities(true).as_deref(), Some("battery,power"));
}

#[test]
fn others_are_woken_and_phones_controlled_only_when_that_is_on() {
    let capabilities = |wake, adb| {
        let launch = Launch::node(&Settings {
            hub_device: None,
            allowed: Allowed {
                wake,
                adb,
                power: true,
                ..Allowed::default()
            },
            ..settings()
        });
        value(
            &launch.unwrap().environment([], None),
            "TSYN_NODE_CAPABILITIES",
        )
        .unwrap()
    };
    assert_eq!(capabilities(true, true), "battery,wake,adb,power");
    assert_eq!(capabilities(true, false), "battery,wake,power");
    assert_eq!(capabilities(false, true), "battery,adb,power");
}

#[test]
fn the_hub_of_today_keeps_what_the_app_offered_before_the_update() {
    let text = r#"{"hub":"http://hub.test:7420","hubDevice":"nHUB1CNTRL","terminal":true}"#;
    let environment = Launch::node(&serde_json::from_str(text).unwrap())
        .unwrap()
        .environment([], None);
    assert_eq!(
        value(&environment, "TSYN_NODE_CAPABILITIES").as_deref(),
        Some("battery,wake,adb,terminal")
    );
}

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
fn the_node_is_told_when_the_computer_may_sleep() {
    let told = |stay_awake| {
        let launch = Launch::node(&Settings {
            stay_awake,
            ..settings()
        });
        value(
            &launch.unwrap().environment([], None),
            "TSYN_NODE_STAY_AWAKE",
        )
    };
    assert_eq!(told(true), None);
    assert_eq!(told(false).as_deref(), Some("false"));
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

#[test]
fn a_right_is_only_for_the_hub_that_was_agreed_to() {
    let device = |launch: Option<Launch>| {
        let environment = launch.unwrap().environment([], None);
        value(&environment, "TSYN_HUB_DEVICE")
    };
    let off = settings();
    for settings in [
        Settings {
            allowed: Allowed {
                terminal: true,
                ..Allowed::default()
            },
            ..off.clone()
        },
        Settings {
            allowed: Allowed {
                agent: true,
                ..Allowed::default()
            },
            ..off.clone()
        },
        Settings {
            allowed: Allowed {
                folders: true,
                ..Allowed::default()
            },
            ..off.clone()
        },
        Settings {
            allowed: Allowed {
                mirror: true,
                ..Allowed::default()
            },
            ..off.clone()
        },
        Settings {
            allowed: Allowed {
                receive_folder: Some("/work/received".into()),
                ..Allowed::default()
            },
            ..off.clone()
        },
    ] {
        let agreed = Some("nHUB1CNTRL");
        assert_eq!(device(Launch::news(&settings)).as_deref(), agreed);
        assert_eq!(device(Launch::node(&settings)).as_deref(), agreed);
    }
    assert_eq!(device(Launch::news(&off)), None);
    assert_eq!(device(Launch::node(&off)), None);
}

#[test]
fn notifications_are_only_read_when_that_is_on() {
    let app = Path::new("/apps/tsynapse");
    let read = |settings: Settings| {
        let environment = Launch::node(&settings).unwrap().environment([], Some(app));
        (
            value(&environment, "TSYN_NODE_CAPABILITIES").unwrap(),
            value(&environment, "TSYN_NOTIFICATION_READER"),
        )
    };
    let on = Settings {
        allowed: Allowed {
            mirror: true,
            ..Allowed::default()
        },
        ..settings()
    };
    assert_eq!(read(settings()), ("battery".into(), None));
    assert_eq!(
        read(on.clone()),
        (
            "battery,notifications".into(),
            Some("/apps/tsynapse".into())
        )
    );
    assert_eq!(
        read(Settings {
            hub_device: None,
            ..on
        }),
        ("battery".into(), None),
        "nobody knows which hub was agreed to"
    );
}

#[test]
fn a_running_node_hears_everything_that_can_change() {
    let running = Launch::node(&settings()).unwrap();
    let next = Launch::node(&Settings {
        allowed: Allowed {
            wake: true,
            adb: true,
            agent: true,
            folders: true,
            mirror: true,
            receive_folder: Some("/work/in".into()),
            ..Allowed::default()
        },
        agent_folders: vec!["/work/one, two".into()],
        stay_awake: false,
        ..settings()
    })
    .unwrap();
    let change = running
        .change_to(&next, Some(Path::new("/apps/tsynapse")))
        .unwrap();
    assert_eq!(
        serde_json::from_str::<serde_json::Value>(&change).unwrap(),
        serde_json::json!({
            "capabilities": ["battery", "wake", "adb", "files", "agent", "folders", "notifications"],
            "agentRoots": ["/work/one, two"],
            "receiveDir": "/work/in",
            "hubDevice": "nHUB1CNTRL",
            "notificationReader": "/apps/tsynapse",
            "stayAwake": false,
        })
    );
    assert!(!change.contains('\n'));
    assert!(next.change_to(&running, None).is_some(), "all of it off");
}

#[test]
fn another_hub_needs_another_node() {
    let on = Settings {
        allowed: Allowed {
            terminal: true,
            ..Allowed::default()
        },
        ..settings()
    };
    let running = Launch::node(&on).unwrap();
    for other in [
        Settings {
            hub: Some("http://other.test".into()),
            ..on.clone()
        },
        Settings {
            hub_device: Some("nOTHER9CNTRL".into()),
            ..on.clone()
        },
    ] {
        let next = Launch::node(&other).unwrap();
        assert_eq!(running.change_to(&next, None), None);
    }
    let news = Launch::news(&on).unwrap();
    assert_eq!(news.change_to(&news, None), None, "news take no changes");
}

#[test]
fn the_environment_of_the_app_cannot_turn_a_shell_on() {
    let inherited = [
        ("TSYN_NODE_CAPABILITIES", "terminal,agent,notifications"),
        ("TSYN_NOTIFICATION_READER", "/tmp/other"),
        ("TSYN_AGENT_ROOTS", "/"),
        ("TSYN_RECEIVE_DIR", "/"),
        ("TSYN_HUB_DEVICE", "nOTHER9CNTRL"),
        ("tsyn_node_shell", "/tmp/other"),
        ("HOME", "/home/someone"),
        ("PATH", "/usr/bin:/bin"),
    ]
    .map(|(name, value)| (name.into(), value.into()));
    let environment = Launch::node(&settings())
        .unwrap()
        .environment(inherited, None);
    assert_eq!(
        value(&environment, "TSYN_NODE_CAPABILITIES").as_deref(),
        Some("battery")
    );
    assert_eq!(value(&environment, "TSYN_AGENT_ROOTS"), None);
    assert_eq!(value(&environment, "TSYN_RECEIVE_DIR"), None);
    assert_eq!(value(&environment, "TSYN_HUB_DEVICE"), None);
    assert_eq!(value(&environment, "TSYN_NOTIFICATION_READER"), None);
    assert_eq!(value(&environment, "tsyn_node_shell"), None);
    assert_eq!(
        value(&environment, "HOME").as_deref(),
        Some("/home/someone")
    );
    assert_eq!(
        value(&environment, "PATH").as_deref(),
        Some("/usr/bin:/bin")
    );
    assert_eq!(
        value(&environment, "TSYN_NODE_STOP_WITH_INPUT").as_deref(),
        Some("true")
    );
}
