use std::{collections::BTreeMap, ffi::OsString, io, path::Path, process::Stdio, time::Duration};

use tokio::{
    io::{AsyncBufReadExt, AsyncRead, BufReader},
    process::{Child, ChildStdin, Command},
    sync::mpsc,
    time::timeout,
};

const LAST_LINES: Duration = Duration::from_millis(200);

pub struct NodeProcess {
    child: Child,
    input: Option<ChildStdin>,
    lines: mpsc::Receiver<String>,
}

pub enum Output {
    Line(String),
    Ended(String),
}

impl NodeProcess {
    pub fn start(binary: &Path, environment: BTreeMap<OsString, OsString>) -> io::Result<Self> {
        let mut command = Command::new(binary);
        command
            .arg("node")
            .env_clear()
            .envs(environment)
            .stdin(Stdio::piped())
            .stdout(Stdio::null())
            .stderr(Stdio::piped())
            .kill_on_drop(true);
        #[cfg(windows)]
        command.creation_flags(0x0800_0000);
        let mut child = command.spawn()?;
        let (sender, lines) = mpsc::channel(64);
        if let Some(errors) = child.stderr.take() {
            tokio::spawn(forward(errors, sender));
        }
        Ok(Self {
            input: child.stdin.take(),
            child,
            lines,
        })
    }

    pub async fn next(&mut self) -> Output {
        tokio::select! {
            biased;
            Some(line) = self.lines.recv() => Output::Line(line),
            status = self.child.wait() => match timeout(LAST_LINES, self.lines.recv()).await {
                Ok(Some(line)) => Output::Line(line),
                _ => Output::Ended(match status {
                    Ok(status) => status.to_string(),
                    Err(error) => error.to_string(),
                }),
            },
        }
    }

    pub async fn stop(mut self, patience: Duration) {
        drop(self.input.take());
        self.lines.close();
        if timeout(patience, self.child.wait()).await.is_err() {
            log::warn!("the node did not stop in time and is ended");
            if let Err(error) = self.child.kill().await {
                log::error!("the node could not be ended: {error}");
            }
        }
    }
}

async fn forward(output: impl AsyncRead + Unpin, lines: mpsc::Sender<String>) {
    let mut output = BufReader::new(output);
    let mut line = Vec::new();
    while matches!(output.read_until(b'\n', &mut line).await, Ok(read) if read > 0) {
        let text = String::from_utf8_lossy(&line).trim_end().to_owned();
        let _ = lines.send(text).await;
        line.clear();
    }
}
