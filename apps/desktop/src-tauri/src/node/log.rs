use serde::Deserialize;

use super::{Missing, Obstacle, Report, Status};
use crate::text::shorten;

const LINKED: &str = "linked to the hub";
const LINK_DOWN: &str = "the hub link is down";
const CAPABILITY_OFF: &str = "a capability is off";
const CAPABILITY_ON: &str = "a capability is on again";
const CAPABILITY_GONE: &str = "a capability was turned off";
const ELSEWHERE: &str = "another node of this computer is running";
const HERE: &str = "this is the node of this computer now";
const RESTS: &str = "the node rests, so the app can change to a new version";
const CANNOT_REST: &str = "the node cannot rest";
const COULD_REST: &str = "the app asked whether the node could rest";
const WOULD_END: &str = "the app asked what would end with the node";
const LONGEST_REASON: usize = 300;
const LONGEST_LINE: usize = 1000;

#[derive(Default, Deserialize)]
#[serde(default)]
struct Entry {
    level: String,
    msg: String,
    capability: String,
    reason: String,
    device: String,
    capabilities: Vec<String>,
    holder: String,
    hub: String,
    work: Vec<String>,
}

pub struct Reader {
    program: &'static str,
    pub report: Report,
    pub rest: Option<Obstacle>,
    pub could_rest: Option<Obstacle>,
    pub ends: Option<Vec<String>>,
    last_words: Option<String>,
    in_plain_text: bool,
}

impl Reader {
    pub fn new(program: &'static str) -> Self {
        Self {
            program,
            report: Report {
                status: Status::Starting,
                missing: Vec::new(),
            },
            rest: None,
            could_rest: None,
            ends: None,
            last_words: None,
            in_plain_text: false,
        }
    }

    pub fn read(&mut self, line: &str) -> bool {
        let Ok(entry) = serde_json::from_str::<Entry>(line) else {
            self.read_plain(line.trim());
            return false;
        };
        self.in_plain_text = false;
        let line = shorten(line, LONGEST_LINE);
        if entry.level == "INFO" {
            ::log::info!("{}: {line}", self.program);
        } else {
            ::log::warn!("{}: {line}", self.program);
        }
        match entry.msg.as_str() {
            LINKED => {
                self.report.status = Status::Linked {
                    device: entry.device,
                    capabilities: entry.capabilities,
                };
            }
            LINK_DOWN => {
                self.report.status = Status::Unlinked {
                    reason: shorten(&entry.reason, LONGEST_REASON),
                };
            }
            ELSEWHERE => {
                self.report = Report {
                    status: Status::Elsewhere {
                        holder: entry.holder,
                        hub: shorten(&entry.hub, LONGEST_REASON),
                    },
                    missing: Vec::new(),
                };
            }
            HERE => self.report.status = Status::Starting,
            CAPABILITY_OFF => {
                self.found(&entry.capability);
                self.report.missing.push(Missing {
                    capability: entry.capability,
                    reason: shorten(&entry.reason, LONGEST_REASON),
                });
            }
            CAPABILITY_ON => {
                self.found(&entry.capability);
                self.offers(entry.capability);
            }
            CAPABILITY_GONE => {
                self.found(&entry.capability);
                self.withdraws(&entry.capability);
            }
            RESTS => {
                self.rest = Some(None);
                return false;
            }
            CANNOT_REST => {
                self.rest = Some(Some(shorten(&entry.reason, LONGEST_REASON)));
                return false;
            }
            COULD_REST => {
                let reason = shorten(&entry.reason, LONGEST_REASON);
                self.could_rest = Some((!reason.is_empty()).then_some(reason));
                return false;
            }
            WOULD_END => {
                let work = entry.work.iter();
                self.ends = Some(work.map(|one| shorten(one, LONGEST_REASON)).collect());
                return false;
            }
            _ => return false,
        }
        true
    }

    fn found(&mut self, capability: &str) {
        self.report
            .missing
            .retain(|missing| missing.capability != capability);
    }

    fn offers(&mut self, capability: String) {
        if let Status::Linked { capabilities, .. } = &mut self.report.status
            && !capabilities.contains(&capability)
        {
            capabilities.push(capability);
        }
    }

    fn withdraws(&mut self, capability: &str) {
        if let Status::Linked { capabilities, .. } = &mut self.report.status {
            capabilities.retain(|offered| offered != capability);
        }
    }

    fn read_plain(&mut self, text: &str) {
        if text.is_empty() {
            return;
        }
        ::log::error!("{}: {}", self.program, shorten(text, LONGEST_LINE));
        if !self.in_plain_text {
            self.in_plain_text = true;
            self.last_words = Some(shorten(text, LONGEST_REASON));
        }
    }

    pub fn last_words(self) -> Option<String> {
        self.last_words
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::testing::written_lines;

    fn written(line: &str, words: &str) -> String {
        written_lines();
        Reader::new("node").read(line);
        written_lines()
            .into_iter()
            .find(|line| line.contains(words))
            .unwrap()
    }

    const OFFER: &str = include_str!("../../../../../server/internal/node/offer.go");
    const ADAPT: &str = include_str!("../../../../../server/internal/node/adapt.go");
    const SEAT: &str = include_str!("../../../../../server/internal/node/seat/seat.go");
    const LINKS: &str = include_str!("../../../../../server/internal/node/links.go");
    const COMPUTER: &str = include_str!("../../../../../server/cmd/tsyn/computer.go");
    const NOTIFICATIONS: &str =
        include_str!("../../../../../server/internal/node/notifications/notifications.go");

    #[test]
    fn the_node_still_says_what_is_read_here() {
        for (source, words) in [
            (
                LINKS,
                format!("\"{LINKED}\", \"device\", device, \"capabilities\", "),
            ),
            (
                LINKS,
                format!("\"{LINK_DOWN}\", \"retry\", delay, \"reason\", "),
            ),
            (
                OFFER,
                format!("\"{CAPABILITY_OFF}\", \"capability\", o.capability(), \"reason\", "),
            ),
            (
                SEAT,
                format!("\"{ELSEWHERE}\", \"holder\", holder.Kind, \"hub\", "),
            ),
            (SEAT, format!("\"{HERE}\"")),
            (
                SEAT,
                format!("\"{LINK_DOWN}\", \"retry\", left, \"reason\", "),
            ),
            (COMPUTER, format!("messageRests = \"{RESTS}\"")),
            (COMPUTER, format!("messageHolds = \"{CANNOT_REST}\"")),
            (
                COMPUTER,
                "messageHolds, \"reason\", wording.Known(obstacle)".into(),
            ),
            (COMPUTER, format!("messageCould = \"{COULD_REST}\"")),
            (
                COMPUTER,
                "messageCould, \"reason\", wording.Known(c.obstacle())".into(),
            ),
            (COMPUTER, format!("\"{WOULD_END}\"")),
            (COMPUTER, "messageEnds, \"work\", ".into()),
            (
                OFFER,
                format!("\"{CAPABILITY_ON}\", \"capability\", o.capability())"),
            ),
            (
                ADAPT,
                format!("\"{CAPABILITY_GONE}\", \"capability\", capability)"),
            ),
        ] {
            assert!(source.contains(&words), "{words}");
        }
        for words in [
            format!("\"{CAPABILITY_OFF}\", \"capability\", s.capability, \"reason\", "),
            format!("\"{CAPABILITY_ON}\", \"capability\", s.capability)"),
        ] {
            assert!(NOTIFICATIONS.contains(&words), "{words}");
        }
    }

    #[test]
    fn a_capability_that_works_again_is_no_longer_missing() {
        let off = |capability: &str, reason: &str| {
            format!(
                r#"{{"level":"WARN","msg":"a capability is off","capability":"{capability}","reason":"{reason}"}}"#
            )
        };
        let mut reader = Reader::new("node");
        for line in [
            off("adb", "adb was not found"),
            off("notifications", "the bus closed"),
            off("notifications", "the bus is away"),
        ] {
            assert!(reader.read(&line));
        }
        let missing = |capability: &str, reason: &str| Missing {
            capability: capability.into(),
            reason: reason.into(),
        };
        let adb = missing("adb", "adb was not found");
        assert_eq!(
            reader.report.missing,
            [adb.clone(), missing("notifications", "the bus is away")]
        );
        assert!(reader.read(
            r#"{"level":"INFO","msg":"a capability is on again","capability":"notifications"}"#
        ));
        assert_eq!(reader.report.missing, [adb]);
    }

    #[test]
    fn another_node_of_this_computer_can_have_the_link() {
        let mut reader = Reader::new("node");
        for line in [
            r#"{"level":"WARN","msg":"a capability is off","capability":"files","reason":"the disk is away"}"#,
            r#"{"level":"WARN","msg":"another node of this computer is running","holder":"service","hub":"http://hub.test"}"#,
        ] {
            assert!(reader.read(line));
        }
        assert_eq!(reader.report.missing, []);
        assert_eq!(
            reader.report.status,
            Status::Elsewhere {
                holder: "service".into(),
                hub: "http://hub.test".into(),
            }
        );
        assert!(reader.read(r#"{"level":"INFO","msg":"this is the node of this computer now"}"#));
        assert_eq!(reader.report.status, Status::Starting);
    }

    #[test]
    fn a_capability_that_comes_later_is_offered() {
        let mut reader = Reader::new("node");
        for line in [
            r#"{"level":"WARN","msg":"a capability is off","capability":"files","reason":"the disk is away"}"#,
            r#"{"level":"INFO","msg":"linked to the hub","device":"nHUB1CNTRL","capabilities":["wake"]}"#,
            r#"{"level":"INFO","msg":"a capability is on again","capability":"files"}"#,
            r#"{"level":"INFO","msg":"a capability is on again","capability":"files"}"#,
        ] {
            assert!(reader.read(line));
        }
        assert_eq!(reader.report.missing, []);
        assert_eq!(
            reader.report.status,
            Status::Linked {
                device: "nHUB1CNTRL".into(),
                capabilities: vec!["wake".into(), "files".into()],
            }
        );
    }

    #[test]
    fn a_capability_that_was_turned_off_is_gone_and_not_missing() {
        let mut reader = Reader::new("node");
        for line in [
            r#"{"level":"WARN","msg":"a capability is off","capability":"files","reason":"the disk is away"}"#,
            r#"{"level":"INFO","msg":"linked to the hub","device":"nHUB1CNTRL","capabilities":["wake","terminal"]}"#,
            r#"{"level":"INFO","msg":"a capability was turned off","capability":"files"}"#,
            r#"{"level":"INFO","msg":"a capability was turned off","capability":"terminal"}"#,
        ] {
            assert!(reader.read(line));
        }
        assert_eq!(reader.report.missing, []);
        assert_eq!(
            reader.report.status,
            Status::Linked {
                device: "nHUB1CNTRL".into(),
                capabilities: vec!["wake".into()],
            }
        );
    }

    #[test]
    fn the_state_follows_the_log() {
        let mut reader = Reader::new("node");
        assert!(reader.read(
            r#"{"level":"WARN","msg":"a capability is off","capability":"adb","reason":"adb was not found"}"#
        ));
        assert!(
            reader.read(r#"{"level":"INFO","msg":"linked to the hub","device":"nHUB1CNTRL","capabilities":["wake"]}"#)
        );
        let linked = Status::Linked {
            device: "nHUB1CNTRL".into(),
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
        let mut reader = Reader::new("node");
        for line in ["tsyn: read the settings", "", "  ", "{\"msg\":\"bye\"}"] {
            assert!(!reader.read(line));
        }
        assert_eq!(
            reader.last_words().as_deref(),
            Some("tsyn: read the settings")
        );
    }

    #[test]
    fn a_crash_is_explained_by_its_first_line() {
        let mut reader = Reader::new("node");
        for line in [
            "a warning from long ago",
            r#"{"level":"INFO","msg":"linked to the hub"}"#,
            "panic: the battery exploded",
            "",
            "goroutine 1 [running]:",
            "main.main()",
            "\t/src/main.go:4 +0x2c",
        ] {
            reader.read(line);
        }
        assert_eq!(
            reader.last_words().as_deref(),
            Some("panic: the battery exploded")
        );
    }

    #[test]
    fn the_log_keeps_the_cause_of_an_error() {
        let line = r#"{"level":"ERROR","msg":"start a shell","error":"fork/exec /bin/zsh: too many processes"}"#;
        let written = written(line, "start a shell");
        assert!(written.contains("fork/exec /bin/zsh: too many processes"));
    }

    #[test]
    fn one_line_cannot_fill_the_log() {
        let flood = "a".repeat(1 << 20);
        let entry = format!(r#"{{"level":"WARN","msg":"flood one","reason":"{flood}"}}"#);
        for (line, words) in [
            (entry, "flood one"),
            (format!("flood two {flood}"), "flood two"),
        ] {
            assert!(written(&line, words).chars().count() < LONGEST_LINE + 10);
        }
    }
}
