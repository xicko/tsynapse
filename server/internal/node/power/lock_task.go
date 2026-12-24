package power

import (
	"bytes"
	"encoding/xml"
	"fmt"

	"golang.org/x/text/encoding/unicode"
)

func lockTask(account, systemFolder string) (string, error) {
	task := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <Description>Locks the screen for tsynapse, once</Description>
  </RegistrationInfo>
  <Principals>
    <Principal id="Author">
      <UserId>%s</UserId>
      <LogonType>InteractiveToken</LogonType>
      <RunLevel>LeastPrivilege</RunLevel>
    </Principal>
  </Principals>
  <Settings>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <AllowStartOnDemand>true</AllowStartOnDemand>
    <Enabled>true</Enabled>
    <ExecutionTimeLimit>PT1M</ExecutionTimeLimit>
    <Priority>4</Priority>
  </Settings>
  <Actions Context="Author">
    <Exec>
      <Command>%s</Command>
      <Arguments>user32.dll,LockWorkStation</Arguments>
    </Exec>
  </Actions>
</Task>
`, escapeXML(account), escapeXML(systemFolder+`\rundll32.exe`))
	return unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewEncoder().String(task)
}

func escapeXML(text string) string {
	var escaped bytes.Buffer
	_ = xml.EscapeText(&escaped, []byte(text))
	return escaped.String()
}
