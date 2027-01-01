#[cfg(not(target_os = "linux"))]
use super::LookedAt;
#[cfg(target_os = "macos")]
use super::Menu;
use super::{Asks, Choice, Download, Leaving, Note, Reason, Rights, Tray, Update, Words};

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
    copy: "Copy",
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
                "Everyone who can use the hub at {hub} will be able to start AI agents on \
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
    explorer: Asks {
        title: "Show all files of this computer?",
        text: |hub| {
            format!(
                "Everyone who can use the hub at {hub} will be able to open, change and delete \
                 all your files on this computer, from any of their devices, also while nobody \
                 sits here."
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
    camera: Asks {
        title: "Show the camera of this computer?",
        text: |hub| {
            format!(
                "You will be able to see live what the cameras of this computer see, from your \
                 other devices through the hub at {hub}. Other people on the hub cannot. Each \
                 time, a message on this computer says who looks."
            )
        },
    },
    #[cfg(not(target_os = "linux"))]
    looked_at: LookedAt {
        title: "The camera is on",
        looks: |login, device| match device {
            Some(device) => format!("{login} looks at the camera of this computer, from {device}."),
            None => format!("{login} looks at the camera of this computer."),
        },
        stop: "Stop",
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
        reload: Choice {
            title: "Reload the page?",
            no: "Keep it",
            yes: "Reload",
        },
        reload_loses: "What you typed is gone then, and an upload stops.",
        starts_again: "The app starts again.",
        ends: "This ends on this computer:",
        sends: |files| match files {
            1 => "a file is being sent".into(),
            _ => format!("{files} files are being sent"),
        },
        downloads: "a file is being downloaded",
        fetches: "a download, which goes on when the app is open again",
        pages: "typed text or an upload in the app",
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
    starts_by_itself: Note {
        title: "tsynapse starts with this computer now",
        body: "It connects in the background when you log in. The settings have a switch for it.",
    },
    shares_texts: Note {
        title: "One clipboard for your devices",
        body: "What you copy on this computer now goes to your other devices, and what you copy \
               there comes here. What looks like a password stays here. You can turn it off in \
               the settings of this app.",
    },
    shares_pictures: Note {
        title: "Pictures are sent by themselves, too",
        body: "Screenshots and other pictures that you copy on this computer now go to your other \
               devices, too. Nothing looks for a password in them. You can turn it off on the \
               page Copied.",
    },
    #[cfg(windows)]
    proves_the_mirror: Note {
        title: "Notifications of this computer",
        body: "This one checks that tsynapse can read them.",
    },
    another_hub: "The hub of this computer changed",
    no_longer_offers: |names| {
        let list = match names {
            [others @ .., last] if !others.is_empty() => {
                format!("{} and {last}", others.join(", "))
            }
            _ => names.concat(),
        };
        format!(
            "It no longer offers {list}, until you allow that again in the settings of this app."
        )
    },
    rights: Rights {
        receiving: "receiving files",
        terminal: "a shell",
        agents: "agents",
        folders: "synced folders",
        explorer: "all its files",
        mirror: "its notifications",
        camera: "its camera",
        paste: "pasting from the panel",
        wake: "waking other devices",
        adb: "control of phones",
        sleep: "sleep",
        shutdown: "shutdown",
    },
    download: Download {
        finished: "Download finished",
        is_there: |name| format!("{name} is in Downloads"),
        failed: "Download failed",
        is_missing: |name| format!("{name} was not saved"),
        unnamed: "The file",
    },
    files: "Files",
    reason,
    problem: ToString::to_string,
};

fn reason(reason: Reason) -> &'static str {
    match reason {
        Reason::ClipboardOnWayland => {
            "This desktop uses Wayland, so what you copy here is not shared by itself. Send it \
             from the page Copied, or with tsyn copy in a terminal."
        }
        Reason::NoClipboard => "This computer has no clipboard that an app can use.",
        #[cfg(target_os = "macos")]
        Reason::MacKeepsTheClipboard => {
            "macOS does not let tsynapse read the clipboard. Allow it in System Settings, Privacy \
             & Security, Paste from Other Apps."
        }
        #[cfg(target_os = "macos")]
        Reason::MacKeepsTheCamera => {
            "macOS does not let tsynapse use the camera. Allow it in System Settings, Privacy & \
             Security, Camera."
        }
        #[cfg(windows)]
        Reason::WindowsKeepsTheCamera => {
            "Windows does not let tsynapse use the camera. Allow it in the privacy settings of \
             Windows, under Camera, also for desktop apps."
        }
        Reason::KeysOnWayland => "This desktop uses Wayland, where no app can wait for keys.",
        Reason::KeysTaken => "Another program uses these keys. Choose others in the settings.",
        Reason::WindowOpen => "the window is open",
        Reason::PageUnfinished => "the page holds something unfinished",
        Reason::AskedToUpdate => "it asked whether to update",
        Reason::WorkRuns => "something still runs on this computer",
        Reason::NodeSilent => "the node does not answer",
        #[cfg(target_os = "macos")]
        Reason::DidNotOpen => "macOS could not open it, so the version before is back",
        #[cfg(target_os = "macos")]
        Reason::DidNotStart => "it did not start, so the version before is back",
        #[cfg(target_os = "macos")]
        Reason::Stopped => "it stopped before it reached the hub, so the version before is back",
        #[cfg(not(windows))]
        Reason::MacHidesNotifications => {
            "macOS does not let any app read the notifications of other apps"
        }
        #[cfg(windows)]
        Reason::WindowsRefuses => {
            "Windows does not let this app read notifications. Allow it in the privacy \
             settings of Windows, under Notifications"
        }
        #[cfg(windows)]
        Reason::WindowsShowsNone => {
            "Windows says that this app may read notifications, but shows it none. Some computers \
             show them only to apps from signed packages"
        }
    }
}
