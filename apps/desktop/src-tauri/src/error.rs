use serde::{Serialize, Serializer};

use crate::{
    address::AddressError,
    words::{Reason, words},
};

#[derive(Debug, thiserror::Error)]
pub enum Error {
    #[error(transparent)]
    Address(#[from] AddressError),
    #[error("the settings could not be saved: {0}")]
    Settings(std::io::Error),
    #[error("this app does not find its own program: {0}")]
    OwnProgram(std::io::Error),
    #[error("start at login could not be changed: {0}")]
    StartAtLogin(#[from] tauri_plugin_autostart::Error),
    #[error("the notification could not be shown: {0}")]
    Notification(#[from] tauri_plugin_notification::Error),
    #[error("the message could not be shown: {0}")]
    Message(#[from] notify_rust::error::Error),
    #[cfg(windows)]
    #[error("Windows did not take the message: {0}")]
    Toast(#[from] windows::core::Error),
    #[error("the update failed: {0}")]
    Update(#[from] tauri_plugin_updater::Error),
    #[error("this computer must be connected to the hub first")]
    NotLinked,
    #[error("turn on \"Show notifications\" first, so that the app is connected to the hub")]
    NoNews,
    #[error("answer the question that is already open")]
    AlreadyAsked,
    #[error("you just said no, so nothing asks again for {0} seconds")]
    JustRefused(u64),
    #[error("the hub changed while you were asked, so nothing was turned on")]
    AnotherHub,
    #[error("choose a folder for agents first")]
    NoAgentFolder,
    #[error("the name of the folder contains a character that the node cannot read")]
    FolderName,
    #[error("the folder for files is not there")]
    NoReceiveFolder,
    #[error("the folder could not be opened: {0}")]
    Open(#[from] tauri_plugin_opener::Error),
    #[error("the file could not be read: {0}")]
    FileToSend(std::io::Error),
    #[error("the file could not be read: it changed after it was chosen")]
    FileChanged,
    #[error("the file could not be copied: {0}")]
    NotCopied(std::io::Error),
    #[error("the file did not arrive this way: {0}")]
    NotDelivered(String),
    #[error("the file did not arrive: it was interrupted")]
    DeliveryInterrupted,
    #[error("{0}")]
    Mirror(Reason),
    #[error("that did not reach the clipboard: {0}")]
    Clipboard(String),
    #[error("these keys cannot open the panel: {0}")]
    Keys(#[from] tauri_plugin_global_shortcut::Error),
    #[error("use Ctrl, Alt or Cmd together with another key")]
    PlainKey,
    #[error("these keys open the other part of the panel")]
    KeysOfTheOtherPart,
    #[error("this address is not in the tailnet")]
    OutsideTailnet,
    #[error("this is not a session")]
    NoSession,
    #[error("no program here opens the screen of this computer")]
    NoScreenProgram,
    #[cfg(windows)]
    #[error("Remote Desktop did not start: {0}")]
    RemoteDesktop(std::io::Error),
    #[error("the list of the menu cannot be read: {0}")]
    Menu(#[from] serde_json::Error),
    #[error("the search for a hub failed: {0}")]
    Search(String),
    #[error("the search for a hub took too long")]
    SearchTooLong,
    #[error("this version cannot update itself")]
    NoUpdates,
    #[error(
        "the hub is not in the tailnet and has no https address, so no update is taken from it"
    )]
    HubOutside,
    #[cfg(target_os = "macos")]
    #[error("this copy runs from a disk image or a passing folder. Put it into Applications first")]
    NotInstalled,
    #[error("the hub did not answer")]
    HubSilent,
    #[error("the hub sent a file that was not signed for this app")]
    Untrusted,
    #[error("the file of the hub is too large")]
    TooLarge,
    #[error(transparent)]
    App(#[from] tauri::Error),
}

impl Error {
    pub fn said(&self) -> String {
        (words().problem)(self)
    }
}

impl Serialize for Error {
    fn serialize<S: Serializer>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error> {
        serializer.serialize_str(&self.said())
    }
}

pub type Result<T> = std::result::Result<T, Error>;
