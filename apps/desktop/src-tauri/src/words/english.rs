#[cfg(target_os = "macos")]
use super::Menu;
use super::{Asks, Choice, Leaving, Tray, Update, Words};

pub const ENGLISH: Words = Words {
    #[cfg(target_os = "macos")]
    menu: Menu {
        about: "About tsynapse",
        services: "Services",
        hide: "Hide tsynapse",
        hide_others: "Hide Others",
        show_all: "Show All",
        file: "File",
        close: "Close",
        edit: "Edit",
        undo: "Undo",
        redo: "Redo",
        cut: "Cut",
        copy: "Copy",
        paste: "Paste",
        select_all: "Select All",
        view: "View",
        reload: "Reload",
        full_screen: "Toggle Full Screen",
        go: "Go",
        window: "Window",
        minimize: "Minimize",
        zoom: "Zoom",
        all_to_front: "Bring All to Front",
        help: "Help",
    },
    quit: "Quit tsynapse",
    tray: Tray {
        open: "Open tsynapse",
        panel: "Open the panel",
        copied: "Copied texts",
        requests: |waiting| match waiting {
            0 => "No agent waits for you".into(),
            1 => "1 request of an agent waits".into(),
            _ => format!("{waiting} requests of agents wait"),
        },
    },
    cancel: "Cancel",
    allow: "Allow",
    keep_off: "Keep it off",
    wake: Asks {
        title: "Wake other devices through this computer?",
        text: |hub| {
            format!(
                "Everyone who can use the hub at {hub} will be able to wake the devices in the \
                 network of this computer, from any of their own."
            )
        },
    },
    adb: Asks {
        title: "Control phones through this computer?",
        text: |hub| {
            format!(
                "Everyone who can use the hub at {hub} will be able to control each phone that is \
                 paired with this computer: see its screen, press on it, run commands and install \
                 apps, once the hub trusts this computer with it."
            )
        },
    },
    power: Asks {
        title: "Let your devices turn this computer off?",
        text: |hub| {
            format!(
                "Everyone who can use the hub at {hub} will be able to put this computer to \
                 sleep, shut it down, restart it or lock it from any of their devices, also while \
                 you work here."
            )
        },
    },
    terminal: Asks {
        title: "Allow a shell on this computer?",
        text: |hub| {
            format!(
                "Everyone who can use the hub at {hub} will be able to open a shell on this \
                 computer and run any command as you, from any of their devices, also while \
                 nobody sits here."
            )
        },
    },
    agents: Asks {
        title: "Allow agents on this computer?",
        text: |hub| {
            format!(
                "Everyone who can use the hub at {hub} will be able to start coding agents on \
                 this computer. An agent works as you in the folders that you chose: it can read \
                 and change their files and run commands."
            )
        },
    },
    folders: Asks {
        title: "Sync folders of this computer?",
        text: |hub| {
            format!(
                "Everyone who can use the hub at {hub} will be able to choose a folder in your \
                 home folder. Its files go to the other computers that hold it, and what changes \
                 or is deleted there changes here, too."
            )
        },
    },
    mirror: Asks {
        title: "Send the notifications of this computer?",
        text: |hub| {
            format!(
                "Everyone who can use the hub at {hub} will be able to read the notifications of \
                 this computer on any of their devices, with their full text. That includes \
                 private messages and one-time codes."
            )
        },
    },
    paste: Asks {
        title: "Paste from the panel into other programs?",
        text: |hub| {
            format!(
                "What you choose in the panel will go straight into the program in front, also \
                 into an open terminal. The list has texts from every device of the hub at {hub}."
            )
        },
    },
    folder_for_agents: "Choose a folder that agents may work in",
    folder_for_files: "Choose the folder for files from your devices",
    leaving: Leaving {
        quit: Choice {
            title: "Quit tsynapse?",
            no: "Keep it open",
            yes: "Quit",
        },
        update: Choice {
            title: "Update tsynapse now?",
            no: "Not now",
            yes: "Update now",
        },
        starts_again: "The app starts again.",
        ends: "This ends on this computer:",
        unchecked: "What runs on this computer could not be checked. Agents, terminals and \
                    transfers end.",
    },
    update: Update {
        title: "Do you want to update tsynapse?",
        now: "Update now",
        later: "Later",
        ready: |release| {
            format!(
                "Version {release} is ready. Without an answer it is installed while the window \
                 is closed."
            )
        },
        on_hub: |release| format!("Version {release} is on your hub."),
    },
};
