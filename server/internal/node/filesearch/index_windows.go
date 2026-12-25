package filesearch

import (
	"os"
	"os/exec"
	"path/filepath"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	queryVariable = "TSYN_FILE_SEARCH"

	askIndex = `$ErrorActionPreference = 'Stop'
$connection = New-Object System.Data.OleDb.OleDbConnection 'Provider=Search.CollatorDSO;Extended Properties=''Application=Windows'';'
$connection.Open()
$command = $connection.CreateCommand()
$command.CommandText = $env:` + queryVariable + `
$rows = $command.ExecuteReader()
$output = [Console]::OpenStandardOutput()
while ($rows.Read()) {
  $line = [Text.Encoding]::UTF8.GetBytes([string]$rows.GetValue(0) + [char]0)
  $output.Write($line, 0, $line.Length)
}
$output.Flush()`
)

func systemList() list {
	return list{
		source:  nodelink.SourceWindowsSearch,
		program: filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"),
		begin: func(command *exec.Cmd, words []string) {
			command.Args = append(command.Args, "-NoProfile", "-NonInteractive", "-Command", askIndex)
			command.Env = append(command.Env, queryVariable+"="+windowsQuery(words))
		},
		path: windowsPath,
	}
}
