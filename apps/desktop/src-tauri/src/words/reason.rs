use std::fmt::{self, Display, Formatter};

use serde::{Serialize, Serializer};

use super::{english::ENGLISH, words};

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Reason {
    ClipboardOnWayland,
    NoClipboard,
    #[cfg(target_os = "macos")]
    MacKeepsTheClipboard,
    #[cfg(target_os = "macos")]
    MacKeepsTheCamera,
    #[cfg(windows)]
    WindowsKeepsTheCamera,
    KeysOnWayland,
    KeysTaken,
    WindowOpen,
    PageUnfinished,
    AskedToUpdate,
    WorkRuns,
    NodeSilent,
    #[cfg(target_os = "macos")]
    DidNotOpen,
    #[cfg(target_os = "macos")]
    DidNotStart,
    #[cfg(target_os = "macos")]
    Stopped,
    #[cfg(not(windows))]
    MacHidesNotifications,
    #[cfg(windows)]
    WindowsRefuses,
    #[cfg(windows)]
    WindowsShowsNone,
}

impl Reason {
    pub fn said(self) -> String {
        (words().reason)(self).into()
    }
}

impl Display for Reason {
    fn fmt(&self, formatter: &mut Formatter<'_>) -> fmt::Result {
        formatter.write_str((ENGLISH.reason)(*self))
    }
}

impl Serialize for Reason {
    fn serialize<S: Serializer>(&self, serializer: S) -> Result<S::Ok, S::Error> {
        serializer.serialize_str((words().reason)(*self))
    }
}
