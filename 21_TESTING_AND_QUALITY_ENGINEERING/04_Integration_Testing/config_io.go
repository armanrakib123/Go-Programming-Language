package integrationtesting

import "os"

func WriteTempConfig(dir, content string) (string, error) {
	p := dir + "/app.conf"
	return p, os.WriteFile(p, []byte(content), 0o600)
}
