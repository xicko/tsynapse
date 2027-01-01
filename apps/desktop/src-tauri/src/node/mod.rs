mod child;
mod deliveries;
mod launch;
mod log;
mod rights;
mod search;
mod supervisor;

#[cfg(unix)]
#[cfg(test)]
pub use child::install_program;
#[cfg(not(target_os = "linux"))]
pub use child::spawn_alone;
pub use deliveries::{Deliveries, Order, Progress, Wish};
pub use launch::{Launch, inherited};
pub use search::{FoundHub, find_hubs};
pub use supervisor::Supervisor;

use std::collections::BTreeMap;

use serde::{Deserialize, Serialize};
use url::Url;

use crate::{address::web_page, clipboard::Clip};

const PAGE: &str = "page";

#[cfg(test)]
pub fn sidecar() -> std::path::PathBuf {
    let extension = std::env::consts::EXE_SUFFIX;
    let name = format!("tsyn-{}{extension}", env!("TAURI_ENV_TARGET_TRIPLE"));
    std::path::Path::new(env!("CARGO_MANIFEST_DIR"))
        .join("binaries")
        .join(name)
}

#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize)]
#[serde(
    tag = "state",
    rename_all = "camelCase",
    rename_all_fields = "camelCase"
)]
pub enum Status {
    #[default]
    Off,
    Starting,
    Linked {
        device: String,
        capabilities: Vec<String>,
    },
    Unlinked {
        reason: String,
    },
    Elsewhere {
        holder: String,
        hub: String,
    },
    Stopped {
        reason: String,
        retry_seconds: u64,
    },
}

impl Status {
    pub fn is_running(&self) -> bool {
        matches!(self, Self::Linked { .. } | Self::Unlinked { .. })
    }
}

#[derive(Clone, Debug, PartialEq, Eq, Serialize)]
pub struct Missing {
    pub capability: String,
    pub reason: String,
}

#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize)]
pub struct Report {
    pub status: Status,
    pub missing: Vec<Missing>,
}

#[derive(Clone, Debug, PartialEq, Eq, Deserialize, Serialize)]
pub struct About {
    pub category: String,
    #[serde(flatten)]
    ids: BTreeMap<String, String>,
}

impl About {
    pub fn id(&self, name: &str) -> Option<&str> {
        self.ids.get(name).map(String::as_str)
    }

    pub fn page(&self) -> Option<Url> {
        if self.category != PAGE {
            return None;
        }
        self.ids.get("url").and_then(|address| web_page(address))
    }
}

#[derive(Clone, PartialEq, Eq, Deserialize)]
pub struct Message {
    pub name: Option<String>,
    pub title: String,
    pub body: String,
    pub about: Option<About>,
    #[serde(default)]
    pub code: Option<Code>,
}

#[derive(Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Code {
    pub text: String,
    pub seconds_left: u64,
}

#[derive(Clone, PartialEq, Eq, Deserialize)]
pub struct Kept {
    pub id: String,
    pub kind: String,
}

#[derive(Clone, PartialEq, Eq, Deserialize)]
#[serde(untagged, rename_all_fields = "camelCase")]
pub enum News {
    Message(Message),
    Requests {
        waiting: usize,
    },
    Withdrawn {
        withdraw: Vec<String>,
    },
    Sharing {
        sharing: bool,
        #[serde(default)]
        pictures: bool,
    },
    Paste {
        paste: Clip,
    },
    Kept {
        kept: Kept,
    },
    LetGo {
        let_go: String,
    },
}

#[derive(Serialize)]
#[serde(rename_all = "camelCase")]
pub enum Copying<'a> {
    Copied(&'a str),
    Picture(String),
    Share(&'a str),
}

#[derive(Clone, Copy, Debug, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub enum Reading<'a> {
    Opened(&'a str),
    Closed(&'a str),
}

pub type Obstacle = Option<String>;

pub enum Event {
    Report(Report),
    News(News),
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_program_and_the_app_say_what_is_over() {
        let line = r#"{"withdraw":["note:1","with file:2"]}"#;
        let News::Withdrawn { withdraw } = serde_json::from_str(line).unwrap() else {
            unreachable!();
        };
        assert_eq!(withdraw, ["note:1", "with file:2"]);
        let said = |reading| serde_json::to_string(&reading).unwrap();
        assert_eq!(said(Reading::Opened("note:1")), r#"{"opened":"note:1"}"#);
        assert_eq!(said(Reading::Closed("note:1")), r#"{"closed":"note:1"}"#);
    }

    #[test]
    fn a_message_can_bring_a_code_to_copy() {
        let code = |line| match serde_json::from_str(line).unwrap() {
            News::Message(message) => message.code,
            _ => unreachable!(),
        };
        let brought = code(
            r#"{"name":"code:1","title":"482 913","body":"","code":{"text":"482913","secondsLeft":540}}"#,
        );
        assert!(brought.is_some_and(|code| code.text == "482913" && code.seconds_left == 540));
        assert!(code(r#"{"name":"note:1","title":"Built","body":""}"#).is_none());
    }

    #[test]
    fn the_program_and_the_app_speak_about_the_clipboard() {
        let news = |line| serde_json::from_str::<News>(line).ok();
        assert!(matches!(
            news(r#"{"sharing":true}"#),
            Some(News::Sharing {
                sharing: true,
                pictures: false
            })
        ));
        assert!(matches!(
            news(r#"{"sharing":true,"pictures":true}"#),
            Some(News::Sharing { pictures: true, .. })
        ));
        assert!(matches!(
            news(r#"{"kept":{"id":"1","kind":"password"}}"#),
            Some(News::Kept { kept }) if kept.id == "1" && kept.kind == "password"
        ));
        assert!(matches!(
            news(r#"{"letGo":"1"}"#),
            Some(News::LetGo { let_go }) if let_go == "1"
        ));
        assert!(matches!(
            news(r#"{"paste":{"text":"Buy milk","secondsOld":2}}"#),
            Some(News::Paste { .. })
        ));
        assert!(matches!(
            news(r#"{"paste":{"picture":"iVBORw==","secondsOld":2}}"#),
            Some(News::Paste { .. })
        ));
        assert!(news(r#"{"paste":{"picture":"not a picture","secondsOld":2}}"#).is_none());
        assert!(news(r#"{"something":"new"}"#).is_none());
        let said = |copying| serde_json::to_string(&copying).unwrap();
        assert_eq!(said(Copying::Copied("a\nb")), r#"{"copied":"a\nb"}"#);
        let picture = Copying::Picture("iVBORw==".into());
        assert_eq!(said(picture), r#"{"picture":"iVBORw=="}"#);
        assert_eq!(said(Copying::Share("1")), r#"{"share":"1"}"#);
    }
}
