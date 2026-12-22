use serde::Deserialize;

use super::{Missing, Report, Status};
use crate::text::shorten;

const LINKED: &str = "linked to the hub";
const LINK_DOWN: &str = "the hub link is down";
const CAPABILITY_OFF: &str = "a capability is off";
const LONGEST_REASON: usize = 300;

#[derive(Default, Deserialize)]
#[serde(default)]
struct Entry {
    level: String,
    msg: String,
    capability: String,
    reason: String,
    capabilities: Vec<String>,
}

#[derive(Default)]
pub struct Reader {
    pub report: Report,
    last_words: Option<String>,
}

impl Reader {
    pub fn read(&mut self, line: &str) -> bool {
        let Ok(entry) = serde_json::from_str::<Entry>(line) else {
            if !line.trim().is_empty() {
                self.last_words = Some(shorten(line.trim(), LONGEST_REASON));
                ::log::error!("node: {line}");
            }
            return false;
        };
        if entry.level == "INFO" {
            ::log::info!("node: {}", entry.msg);
        } else {
            ::log::warn!("node: {} {} {}", entry.msg, entry.capability, entry.reason);
        }
        match entry.msg.as_str() {
            LINKED => {
                self.report.status = Status::Linked {
                    capabilities: entry.capabilities,
                };
            }
            LINK_DOWN => {
                self.report.status = Status::Unlinked {
                    reason: shorten(&entry.reason, LONGEST_REASON),
                };
            }
            CAPABILITY_OFF => self.report.missing.push(Missing {
                capability: entry.capability,
                reason: shorten(&entry.reason, LONGEST_REASON),
            }),
            _ => return false,
        }
        true
    }

    pub fn last_words(self) -> Option<String> {
        self.last_words
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const NODE: &str = include_str!("../../../../../server/internal/node/node.go");

    #[test]
    fn the_node_still_says_what_is_read_here() {
        for words in [
            format!("\"{LINKED}\", \"capabilities\", "),
            format!("\"{LINK_DOWN}\", \"retry\", delay, \"reason\", "),
            format!("\"{CAPABILITY_OFF}\", \"capability\", executor.Capability(), \"reason\", "),
        ] {
            assert!(NODE.contains(&words), "{words}");
        }
    }

    #[test]
    fn the_state_follows_the_log() {
        let mut reader = Reader::default();
        assert!(reader.read(
            r#"{"level":"WARN","msg":"a capability is off","capability":"adb","reason":"adb was not found"}"#
        ));
        assert!(
            reader.read(r#"{"level":"INFO","msg":"linked to the hub","capabilities":["wake"]}"#)
        );
        let linked = Status::Linked {
            capabilities: vec!["wake".into()],
        };
        assert_eq!(reader.report.status, linked);
        assert!(!reader.read(r#"{"level":"INFO","msg":"something else","reason":"no"}"#));
        assert_eq!(reader.report.status, linked);
        assert!(reader.read(
            r#"{"level":"WARN","msg":"the hub link is down","retry":1000000000,"reason":"closed"}"#
        ));
        let unlinked = Status::Unlinked {
            reason: "closed".into(),
        };
        assert_eq!(reader.report.status, unlinked);
        assert_eq!(reader.report.missing[0].capability, "adb");
    }

    #[test]
    fn a_line_that_is_not_a_log_entry_explains_the_end() {
        let mut reader = Reader::default();
        for line in ["tsyn: read the settings", "", "  ", "{\"msg\":\"bye\"}"] {
            assert!(!reader.read(line));
        }
        assert_eq!(
            reader.last_words().as_deref(),
            Some("tsyn: read the settings")
        );
    }
}
