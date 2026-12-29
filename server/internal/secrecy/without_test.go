package secrecy

import (
	"strings"
	"testing"
)

func TestATextIsGivenWithoutItsKeys(t *testing.T) {
	t.Parallel()
	const mark = "[left out here]"
	body := strings.Repeat("MIIEowIBAAKCAQEA+/=\n", 4)
	for text, want := range map[string]string{
		"nothing is secret in `git push origin main`":                                           "nothing is secret in `git push origin main`",
		"use `ghp_" + letters + "`, please":                                                     "use `" + mark + "`, please",
		"TOKEN=ghp_" + letters + "\nPORT=8080":                                                  "TOKEN=" + mark + "\nPORT=8080",
		"one\n\nexport DB_PASSWORD=\"horse-battery\"\ntwo":                                      "one\n\nexport DB_PASSWORD=" + mark + "\ntwo",
		"a\n-----BEGIN RSA PRIVATE KEY-----\n" + body + "-----END RSA PRIVATE KEY-----\nb":      "a\n" + mark + "\nb",
		"-----BEGIN PRIVATE KEY-----\n" + body + "… 900 more":                                   mark + "… 900 more",
		"curl https://example.com/?token=" + letters + "&page=2":                                "curl https://example.com/?token=" + mark,
		"sk-ant-" + letters + " and AKIA" + "ABCDEFGHIJKLMNOP":                                  mark + " and " + mark,
		"git clone https://ann:hunter22@example.com/shop.git now":                               "git clone " + mark + " now",
		"curl -H 'Authorization: Bearer " + letters + letters + "' https://example.com/account": "curl -H 'Authorization: " + mark + "' https://example.com/account",
	} {
		got, count := WithoutKeys(text, mark)
		if got != want {
			t.Errorf("%q became %q, want %q", text, got, want)
		}
		if marks := strings.Count(want, mark); count != marks {
			t.Errorf("%q counted %d, want %d", text, count, marks)
		}
	}
}
