use std::{collections::BTreeMap, ffi::OsString, path::Path, time::Duration};

use serde::{Deserialize, Serialize};
use tokio::time::timeout;

use super::child::{Output, Process};
use crate::error::{Error, Result};

const COMMAND: &str = "find-hub";
const PATIENCE: Duration = Duration::from_secs(15);

#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
pub struct FoundHub {
    pub name: String,
    pub address: String,
}

pub async fn find_hubs(
    binary: &Path,
    environment: BTreeMap<OsString, OsString>,
) -> Result<Vec<FoundHub>> {
    let program = Process::start(binary, COMMAND, environment)
        .map_err(|error| Error::Search(error.to_string()))?;
    timeout(PATIENCE, answer(program))
        .await
        .unwrap_or_else(|_| Err(Error::Search("it took too long".into())))
}

async fn answer(mut program: Process) -> Result<Vec<FoundHub>> {
    let mut last_words = None;
    loop {
        match program.next().await {
            Output::News(line) => {
                return serde_json::from_str(&line)
                    .map_err(|error| Error::Search(error.to_string()));
            }
            Output::Log(line) => last_words = Some(line),
            Output::Ended(status) => return Err(Error::Search(last_words.unwrap_or(status))),
        }
    }
}

#[cfg(unix)]
#[cfg(test)]
mod tests {
    use std::{fs, os::unix::fs::PermissionsExt};

    use tauri::async_runtime::block_on;

    use super::*;

    fn ask(body: &str) -> Result<Vec<FoundHub>> {
        let folder = tempfile::tempdir().unwrap();
        let binary = folder.path().join("tsyn");
        fs::write(&binary, format!("#!/bin/sh\n{body}\n")).unwrap();
        fs::set_permissions(&binary, fs::Permissions::from_mode(0o755)).unwrap();
        block_on(find_hubs(&binary, BTreeMap::new()))
    }

    #[test]
    fn passes_on_what_the_program_found() {
        let found = ask(
            r#"[ "$1" = find-hub ] && echo '[{"name":"attic","address":"http://100.64.0.1:7420"}]'"#,
        );
        let attic = FoundHub {
            name: "attic".into(),
            address: "http://100.64.0.1:7420".into(),
        };
        assert_eq!(found.unwrap(), [attic]);
        assert_eq!(ask("echo '[]'").unwrap(), []);
    }

    #[test]
    fn says_why_nothing_could_be_found() {
        for (body, reason) in [
            (
                "echo 'tsyn: Tailscale is off' >&2; exit 1",
                "Tailscale is off",
            ),
            ("echo surprise", "expected value"),
            ("exit 3", "exit status: 3"),
        ] {
            let error = ask(body).unwrap_err().to_string();
            assert!(error.contains(reason), "{error}");
        }
        let missing = block_on(find_hubs(Path::new("/no/such/tsyn"), BTreeMap::new()));
        assert!(missing.is_err());
    }
}
