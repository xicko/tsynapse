package usual

import "testing"

func TestWhereTheUsualServerOfAdbListens(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		settings map[string]string
		want     Server
	}{
		"as usual":        {nil, Server{"tcp", "127.0.0.1:5037"}},
		"another port":    {map[string]string{"ANDROID_ADB_SERVER_PORT": "5038"}, Server{"tcp", "127.0.0.1:5038"}},
		"another host":    {map[string]string{"ANDROID_ADB_SERVER_ADDRESS": "192.0.2.4"}, Server{"tcp", "192.0.2.4:5037"}},
		"a socket's port": {map[string]string{"ADB_SERVER_SOCKET": "tcp:5039"}, Server{"tcp", "127.0.0.1:5039"}},
		"a socket's host": {map[string]string{"ADB_SERVER_SOCKET": "tcp:192.0.2.4:5039", "ANDROID_ADB_SERVER_PORT": "5038"}, Server{"tcp", "192.0.2.4:5039"}},
		"a name":          {map[string]string{"ADB_SERVER_SOCKET": "tcp:localhost:5039"}, Server{"tcp", "127.0.0.1:5039"}},
		"a file":          {map[string]string{"ADB_SERVER_SOCKET": "localfilesystem:/run/adb.sock"}, Server{"unix", "/run/adb.sock"}},
	} {
		if found := findWith(func(name string) string { return test.settings[name] }); found != test.want {
			t.Errorf("%s: %+v, want %+v", name, found, test.want)
		}
	}
}
