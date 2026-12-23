use std::{collections::BTreeMap, ffi::OsString, io, path::Path, process::Stdio, time::Duration};

use tokio::{
    io::{AsyncBufReadExt, AsyncRead, AsyncReadExt, BufReader},
    process::{Child, ChildStdin, Command},
    sync::mpsc,
    time::timeout,
};

const LAST_LINES: Duration = Duration::from_millis(200);
const LONGEST_LINE: u64 = 16 * 1024;

pub struct Process {
    child: Child,
    input: Option<ChildStdin>,
    lines: mpsc::Receiver<Output>,
}

#[derive(Debug, PartialEq, Eq)]
pub enum Output {
    Log(String),
    News(String),
    Ended(String),
}

impl Process {
    pub fn start(
        binary: &Path,
        command_name: &str,
        environment: BTreeMap<OsString, OsString>,
    ) -> io::Result<Self> {
        let mut command = Command::new(binary);
        command
            .arg(command_name)
            .env_clear()
            .envs(environment)
            .stdin(Stdio::piped())
            .stdout(Stdio::piped())
            .stderr(Stdio::piped())
            .kill_on_drop(true);
        #[cfg(windows)]
        command.creation_flags(0x0800_0000);
        let mut child = command.spawn()?;
        let (sender, lines) = mpsc::channel(64);
        if let Some(errors) = child.stderr.take() {
            tokio::spawn(forward(errors, sender.clone(), Output::Log));
        }
        if let Some(news) = child.stdout.take() {
            tokio::spawn(forward(news, sender, Output::News));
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
            Some(line) = self.lines.recv() => line,
            status = self.child.wait() => match timeout(LAST_LINES, self.lines.recv()).await {
                Ok(Some(line)) => line,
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
            log::warn!("a program did not stop in time and is ended");
            if let Err(error) = self.child.kill().await {
                log::error!("a program could not be ended: {error}");
            }
        }
    }
}

async fn forward(
    output: impl AsyncRead + Unpin,
    lines: mpsc::Sender<Output>,
    kind: fn(String) -> Output,
) {
    let mut output = BufReader::new(output);
    let mut line = Vec::new();
    let mut goes_on = false;
    loop {
        let mut part = (&mut output).take(LONGEST_LINE);
        if !matches!(part.read_until(b'\n', &mut line).await, Ok(read) if read > 0) {
            return;
        }
        if !goes_on {
            let text = String::from_utf8_lossy(&line).trim_end().to_owned();
            let _ = lines.send(kind(text)).await;
        }
        goes_on = !line.ends_with(b"\n");
        line.clear();
    }
}

#[cfg(test)]
mod tests {
    use tauri::async_runtime::block_on;

    use super::*;

    #[test]
    fn the_rest_of_an_endless_line_is_left_out() {
        let output = format!("one\n{}\ntwo\nthree", "a".repeat(5 << 20));
        let (sender, mut lines) = mpsc::channel(64);
        let mut read = Vec::new();
        block_on(async {
            forward(output.as_bytes(), sender, Output::Log).await;
            while let Some(Output::Log(line)) = lines.recv().await {
                read.push(line);
            }
        });
        assert_eq!(read.len(), 4);
        assert_eq!(read[1].len() as u64, LONGEST_LINE);
        assert_eq!([&read[0], &read[2], &read[3]], ["one", "two", "three"]);
    }
}
