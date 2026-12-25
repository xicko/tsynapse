mod child;
mod launch;
mod log;
mod rights;
mod search;
mod supervisor;

pub use launch::{Launch, inherited};
pub use search::{FoundHub, find_hubs};
pub use supervisor::Supervisor;

use std::collections::BTreeMap;

use serde::{Deserialize, Serialize};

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
    pub fn names(&self, id: &str) -> bool {
        self.ids.contains_key(id)
    }
}

#[derive(Clone, PartialEq, Eq, Deserialize)]
pub struct Message {
    pub name: Option<String>,
    pub title: String,
    pub body: String,
    pub about: Option<About>,
}

#[derive(Clone, PartialEq, Eq, Deserialize)]
#[serde(untagged)]
pub enum News {
    Message(Message),
    Requests { waiting: usize },
    Withdrawn { withdraw: Vec<String> },
}

pub type Obstacle = Option<String>;

pub enum Event {
    Report(Report),
    News(News),
}
