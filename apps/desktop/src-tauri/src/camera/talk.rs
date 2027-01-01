use std::{error, fmt};

use serde::{Deserialize, Serialize};

pub const LARGEST: usize = 16 * 1024 * 1024;

#[derive(Clone, Copy, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "kebab-case")]
pub enum End {
    InUse,
    Unplugged,
    NotAllowed,
    Other,
}

impl fmt::Display for End {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        formatter.write_str(match self {
            Self::InUse => "another program uses it",
            Self::Unplugged => "it is gone",
            Self::NotAllowed => "the system refuses it",
            Self::Other => "it does not work",
        })
    }
}

impl error::Error for End {}

#[derive(Clone, Debug, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Camera {
    pub id: String,
    pub name: String,
    pub is_phone: bool,
}

#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize)]
pub struct List {
    pub cameras: Vec<Camera>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub lacks: Option<End>,
}

impl List {
    pub fn has(&self, id: &str) -> bool {
        self.cameras.iter().any(|camera| camera.id == id)
    }
}

#[derive(Clone, Debug, PartialEq, Eq, Deserialize)]
pub struct Looker {
    pub login: String,
    #[serde(default)]
    pub device: String,
}

#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Wish {
    pub number: u32,
    pub camera_id: String,
    pub longest_side: u32,
    pub frames_per_second: u32,
}

#[derive(Debug, PartialEq, Eq, Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum Asked {
    Show { number: u32, lookers: Vec<Looker> },
    Open(Wish),
    Close(u32),
}

#[derive(Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum Said {
    Shown(u32),
    NotShown(u32),
    Stop(bool),
    Opened(u32),
    Ended { number: u32, why: End },
}

#[cfg(test)]
mod tests {
    use serde_json::{from_str, to_string};

    use super::*;

    #[test]
    fn the_node_and_the_app_speak_the_same_way() {
        assert_eq!(
            from_str::<Asked>(
                r#"{"show":{"number":3,"lookers":[{"login":"ann@example.com","device":"phone"}]}}"#
            )
            .unwrap(),
            Asked::Show {
                number: 3,
                lookers: vec![Looker {
                    login: "ann@example.com".into(),
                    device: "phone".into(),
                }],
            }
        );
        let open =
            r#"{"open":{"number":4,"cameraId":"one","longestSide":640,"framesPerSecond":10}}"#;
        assert!(matches!(from_str(open).unwrap(), Asked::Open(wish) if wish.longest_side == 640));
        assert_eq!(
            from_str::<Asked>(r#"{"close":4}"#).unwrap(),
            Asked::Close(4)
        );

        let list = List {
            cameras: vec![Camera {
                id: "one".into(),
                name: "Camera".into(),
                is_phone: true,
            }],
            lacks: Some(End::NotAllowed),
        };
        assert_eq!(
            to_string(&list).unwrap(),
            r#"{"cameras":[{"id":"one","name":"Camera","isPhone":true}],"lacks":"not-allowed"}"#
        );
        assert_eq!(to_string(&List::default()).unwrap(), r#"{"cameras":[]}"#);
        for (said, line) in [
            (Said::Shown(3), r#"{"shown":3}"#),
            (Said::NotShown(3), r#"{"notShown":3}"#),
            (Said::Stop(true), r#"{"stop":true}"#),
            (Said::Opened(4), r#"{"opened":4}"#),
            (
                Said::Ended {
                    number: 4,
                    why: End::InUse,
                },
                r#"{"ended":{"number":4,"why":"in-use"}}"#,
            ),
        ] {
            assert_eq!(to_string(&said).unwrap(), line);
        }
    }
}
