use std::{
    collections::BTreeMap,
    ffi::OsString,
    io, mem,
    path::Path,
    process::Stdio,
    sync::{Mutex, PoisonError},
    time::Duration,
};

use tokio::{
    io::{AsyncBufReadExt, AsyncRead, AsyncReadExt, AsyncWriteExt, BufReader},
    process::{Child, ChildStdin, Command},
    sync::mpsc,
    time::timeout,
};

const LAST_LINES: Duration = Duration::from_millis(200);
const LONGEST_TELLING: Duration = Duration::from_secs(5);
const LONGEST_LOG: u64 = 16 * 1024;
const LONGEST_NEWS: u64 = 16 * 1024 * 1024;

static ONE_AT_A_TIME: Mutex<()> = Mutex::new(());

pub fn spawn_alone(command: &mut Command) -> io::Result<Child> {
    #[cfg(windows)]
    command.creation_flags(0x0800_0000);
    let _turn = ONE_AT_A_TIME.lock().unwrap_or_else(PoisonError::into_inner);
    command.spawn()
}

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
        let mut child = spawn_alone(&mut command)?;
        let (sender, lines) = mpsc::channel(64);
        if let Some(errors) = child.stderr.take() {
            tokio::spawn(forward(errors, sender.clone(), Output::Log, LONGEST_LOG));
        }
        if let Some(news) = child.stdout.take() {
            tokio::spawn(forward(news, sender, Output::News, LONGEST_NEWS));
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

    pub async fn tell(&mut self, line: &str) -> bool {
        let Some(input) = &mut self.input else {
            return false;
        };
        let line = format!("{line}\n");
        let written = async {
            input.write_all(line.as_bytes()).await?;
            input.flush().await
        };
        matches!(timeout(LONGEST_TELLING, written).await, Ok(Ok(())))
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
    longest: u64,
) {
    let mut output = BufReader::new(output);
    let mut line = Vec::new();
    let mut goes_on = false;
    loop {
        let mut part = (&mut output).take(longest);
        if !matches!(part.read_until(b'\n', &mut line).await, Ok(read) if read > 0) {
            return;
        }
        let read = mem::take(&mut line);
        let went_on = mem::replace(&mut goes_on, !read.ends_with(b"\n"));
        if !went_on {
            let text = String::from_utf8_lossy(&read).trim_end().to_owned();
            drop(read);
            let _ = lines.send(kind(text)).await;
        }
    }
}

#[cfg(unix)]
#[cfg(test)]
pub fn install_program(path: &Path, text: &str) {
    use std::{fs, os::unix::fs::PermissionsExt};

    let _turn = ONE_AT_A_TIME.lock().unwrap_or_else(PoisonError::into_inner);
    fs::write(path, text).unwrap();
    fs::set_permissions(path, fs::Permissions::from_mode(0o755)).unwrap();
}

#[cfg(test)]
mod tests {
    #[cfg(unix)]
    use std::{sync::Barrier, thread};

    use tauri::async_runtime::block_on;

    use super::*;

    #[cfg(unix)]
    #[test]
    fn programs_that_start_together_do_not_keep_each_other_alive() {
        const TOGETHER: usize = 8;
        const ROUNDS: usize = 40;
        let ready = Barrier::new(TOGETHER);
        let start = || {
            ready.wait();
            block_on(async { Process::start(Path::new("/bin/cat"), "-", BTreeMap::new()) }).unwrap()
        };
        for _ in 0..ROUNDS {
            let mut programs: Vec<_> = thread::scope(|scope| {
                let starting: Vec<_> = (0..TOGETHER).map(|_| scope.spawn(start)).collect();
                starting
                    .into_iter()
                    .map(|program| program.join().unwrap())
                    .collect()
            });
            for program in &mut programs {
                drop(program.input.take());
                let ended =
                    block_on(async { timeout(Duration::from_secs(5), program.child.wait()).await });
                assert!(ended.is_ok(), "another program holds its input open");
            }
        }
    }

    #[test]
    fn the_rest_of_an_endless_line_is_left_out() {
        let output = format!("one\n{}\ntwo\nthree", "a".repeat(5 << 20));
        let (sender, mut lines) = mpsc::channel(64);
        let mut read = Vec::new();
        block_on(async {
            forward(output.as_bytes(), sender, Output::Log, LONGEST_LOG).await;
            while let Some(Output::Log(line)) = lines.recv().await {
                read.push(line);
            }
        });
        assert_eq!(read.len(), 4);
        assert_eq!(read[1].len() as u64, LONGEST_LOG);
        assert_eq!([&read[0], &read[2], &read[3]], ["one", "two", "three"]);
    }
}
